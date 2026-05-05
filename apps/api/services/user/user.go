package user

import (
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/config"
	"inuang/core/response"
	"inuang/util"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/structs"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserService interface {
	FindByUsername(c *gin.Context, username string) (dbData user.User, err error)
	CacheAdminUserByUid(c *gin.Context, id uint) (err error)
	CacheAdminUserByCode(c *gin.Context, code string) (err error)
	Add(c *gin.Context, addReq req.UserBaseReq) (msg any, dbData user.User)
	Edit(c *gin.Context, editReq req.UserBaseReq) (msg any, dbData user.User)
	Update(c *gin.Context, updateReq req.UserUpdateReq, adminCode string) (msg any, dbData user.User)
	Del(c *gin.Context, code string) (msg any, dbData user.User)
	Disable(c *gin.Context, code string) (msg any, dbData user.User)
}

// NewUserService 初始化
func NewUserService(db *gorm.DB) IUserService {
	return &userService{db: db}
}

// userAdminService 系统管理员服务实现类
type userService struct {
	db      *gorm.DB
	permSrv IUserAdminPermService
	roleSrv IUserRoleService
}

// FindByUsername 根据账号查找管理员
func (adminSrv userService) FindByUsername(c *gin.Context, username string) (dbData user.User, err error) {
	err = adminSrv.db.Where("username = ?", username).Limit(1).First(&dbData).Error
	return
}

// CacheAdminUserByUid 缓存管理员
func (adminSrv userService) CacheAdminUserByUid(c *gin.Context, id uint) (err error) {
	var admin user.User
	err = adminSrv.db.Where("id = ?", id).Limit(1).First(&admin).Error
	if err != nil {
		return
	}
	str, err := util.ToolsUtil.ObjToJson(&admin)
	if err != nil {
		return
	}
	util.RedisUtil.HSet(config.UserConfig.UserManageKey, strconv.FormatUint(uint64(admin.ID), 10), str, 0)
	return nil
}

// CacheAdminUserByCode 缓存管理员
func (adminSrv userService) CacheAdminUserByCode(c *gin.Context, code string) (err error) {
	var admin user.User
	err = adminSrv.db.Where("code = ?", code).Limit(1).First(&admin).Error
	if err != nil {
		return
	}
	str, err := util.ToolsUtil.ObjToJson(&admin)
	if err != nil {
		return
	}
	util.RedisUtil.HSet(config.UserConfig.UserManageKey, code, str, 0)
	return nil
}

// Add 管理员新增
func (adminSrv userService) Add(c *gin.Context, addReq req.UserBaseReq) (msg any, dbData user.User) {
	var userBase user.User
	// 检查username
	r := adminSrv.db.Where("username = ? AND is_delete = ?", addReq.Username, 0).Limit(1).Find(&userBase)
	err := r.Error
	if e := response.CheckErr(err, "Add Find by username err"); e != nil {
		return "Add Find by username err", userBase
	}
	if r.RowsAffected > 0 {
		return "账号已存在换一个吧！", userBase
	}
	// 检查nickname
	r = adminSrv.db.Where("nickname = ? AND is_delete = ?", addReq.Nickname, 0).Limit(1).Find(&userBase)
	err = r.Error
	if e := response.CheckErr(err, "Add Find by nickname err"); e != nil {
		return "Add Find by nickname err", userBase
	}
	if r.RowsAffected > 0 {
		return "昵称已存在换一个吧！", userBase
	}

	passwdLen := len(addReq.Password)
	if !(passwdLen >= 6 && passwdLen <= 20) {
		return "密码必须在6~20位", userBase
	}
	salt := ""
	response.Copy(&userBase, addReq)
	//userAdmin.Role = strconv.FormatUint(uint64(addReq.Role), 10)
	userBase.Salt = salt
	userBase.Password = util.ToolsUtil.MakeBcrypt(strings.TrimSpace(addReq.Password))
	if addReq.Avatar == "" {
		addReq.Avatar = "/api/static/backend_avatar.png"
	}
	userBase.Avatar = util.UrlUtil.ToRelativeUrl(addReq.Avatar)
	userBase.Code = util.GetInstance().Generate32BitStringCode()
	userBase.UpdateUserCode = config.UserConfig.GetUserCode(c)
	userBase.CreateUserCode = config.UserConfig.GetUserCode(c)
	err = adminSrv.db.Create(&userBase).Error
	if e := response.CheckErr(err, "Add Create err"); e != nil {
		return "Add Create err", userBase
	}
	return nil, userBase
}

// Edit 管理员编辑
func (adminSrv userService) Edit(c *gin.Context, editReq req.UserBaseReq) (msg any, dbData user.User) {
	var userBase user.User
	// 检查code
	err := adminSrv.db.Where("code = ? AND is_delete = ?", editReq.Code, 0).Limit(1).First(&user.User{}).Error
	if e := response.CheckErrDBNotRecord(err, "账号不存在了!"); e != nil {
		return "账号不存在了!", userBase
	}
	if e := response.CheckErr(err, "Edit First err"); e != nil {
		return "Edit First err", userBase
	}
	// 检查username
	r := adminSrv.db.Where("username = ? AND is_delete = ? AND code != ?", editReq.Username, 0, editReq.Code).Find(&userBase)
	err = r.Error
	if e := response.CheckErr(err, "Edit Find by username err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return "账号已存在换一个吧！", userBase
	}
	// 检查nickname
	r = adminSrv.db.Where("nickname = ? AND is_delete = ? AND code != ?", editReq.Nickname, 0, editReq.Code).Find(&userBase)
	err = r.Error
	if e := response.CheckErr(err, "Edit Find by nickname err"); e != nil {
		return "Edit Find by nickname err", userBase
	}
	if r.RowsAffected > 0 {
		return "昵称已存在换一个吧！", userBase
	}

	// 更新管理员信息
	adminMap := structs.Map(editReq)
	delete(adminMap, "ID")
	adminMap["Avatar"] = util.UrlUtil.ToRelativeUrl(editReq.Avatar)
	if editReq.Code == config.Config.AdminCode {
		delete(adminMap, "Username")
	}
	if editReq.Password != "" {
		passwdLen := len(editReq.Password)
		if !(passwdLen >= 6 && passwdLen <= 20) {
			return "密码必须在6~20位", userBase
		}
		salt := ""
		adminMap["Salt"] = salt
		adminMap["Password"] = util.ToolsUtil.MakeBcrypt(strings.TrimSpace(editReq.Password))
	} else {
		delete(adminMap, "Password")
	}
	delete(adminMap, "DeptCode")
	delete(adminMap, "PostCode")
	adminMap["UpdateUserCode"] = config.UserConfig.GetUserCode(c)
	err = adminSrv.db.Model(&userBase).Where("code = ?", editReq.Code).Updates(adminMap).Error
	if e := response.CheckErr(err, "Edit Updates err"); e != nil {
		return err.Error(), userBase
	}
	adminSrv.CacheAdminUserByCode(c, editReq.Code)
	// 如果更改自己的密码,则删除旧缓存
	adminCode := config.UserConfig.GetUserCode(c)
	if editReq.Password != "" && editReq.Code == adminCode {
		token := c.Request.Header.Get("token")
		util.RedisUtil.Del(config.UserConfig.UserTokenKey + token)
		adminSetKey := config.UserConfig.UserTokenSet + adminCode
		ts := util.RedisUtil.SGet(adminSetKey)
		if len(ts) > 0 {
			var tokenKeys []string
			for _, t := range ts {
				tokenKeys = append(tokenKeys, config.UserConfig.UserTokenKey+t)
			}
			util.RedisUtil.Del(tokenKeys...)
		}
		util.RedisUtil.Del(adminSetKey)
		util.RedisUtil.SSet(adminSetKey, token)
	}
	err = adminSrv.db.Where("code = ?", editReq.Code).First(&userBase).Error
	if err != nil {
		// 处理查询失败的错误
		return err.Error(), userBase
	}
	return nil, userBase
}

// Update 管理员更新
func (adminSrv userService) Update(c *gin.Context, updateReq req.UserUpdateReq, adminCode string) (msg any, dbData user.User) {
	// 检查id
	var userBase user.User
	err := adminSrv.db.Where("code = ? AND is_delete = ?", adminCode, 0).Limit(1).First(&userBase).Error
	if e := response.CheckErrDBNotRecord(err, "账号不存在了!"); e != nil {
		return "账号不存在了", userBase
	}
	if e := response.CheckErr(err, "Update First err"); e != nil {
		return "Update First err", userBase
	}
	// 更新管理员信息
	adminMap := structs.Map(updateReq)
	delete(adminMap, "CurrPassword")
	avatar := "/api/static/backend_avatar.png"
	if updateReq.Avatar != "" {
		avatar = updateReq.Avatar
	}
	adminMap["Avatar"] = util.UrlUtil.ToRelativeUrl(avatar)
	if updateReq.Password != "" {
		if !util.ToolsUtil.CheckBcrypt(updateReq.CurrPassword, userBase.Password) {
			return "当前密码不正确", userBase
		}
		passwdLen := len(updateReq.Password)
		if !(passwdLen >= 6 && passwdLen <= 20) {
			return "密码必须在6~20位", userBase
		}
		salt := ""
		adminMap["Salt"] = salt
		adminMap["Password"] = util.ToolsUtil.MakeBcrypt(strings.TrimSpace(updateReq.Password))
	} else {
		delete(adminMap, "Password")
	}
	adminMap["UpdateUserCode"] = config.UserConfig.GetUserCode(c)
	err = adminSrv.db.Model(&userBase).Updates(adminMap).Error
	if e := response.CheckErr(err, "Update Updates err"); e != nil {
		return "Update Updates err", userBase
	}
	adminSrv.CacheAdminUserByCode(c, adminCode)
	// 如果更改自己的密码,则删除旧缓存
	if updateReq.Password != "" {
		token := c.Request.Header.Get("token")
		util.RedisUtil.Del(config.UserConfig.UserTokenKey + token)
		adminSetKey := config.UserConfig.UserTokenSet + adminCode
		ts := util.RedisUtil.SGet(adminSetKey)
		if len(ts) > 0 {
			var tokenKeys []string
			for _, t := range ts {
				tokenKeys = append(tokenKeys, config.UserConfig.UserTokenKey+t)
			}
			util.RedisUtil.Del(tokenKeys...)
		}
		util.RedisUtil.Del(adminSetKey)
		util.RedisUtil.SSet(adminSetKey, token)
	}
	err = adminSrv.db.Where("code = ?", adminCode).First(&userBase).Error
	if err != nil {
		// 处理查询失败的错误
		return err.Error(), userBase
	}
	return nil, userBase
}

// Del 管理员删除
func (adminSrv userService) Del(c *gin.Context, code string) (msg any, dbData user.User) {
	var userBase user.User
	err := adminSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&userBase).Error
	if e := response.CheckErrDBNotRecord(err, "账号已不存在!"); e != nil {
		return "账号已不存在", userBase
	}
	if e := response.CheckErr(err, "Del First err"); e != nil {
		return "Del First err", userBase
	}
	if code == config.Config.AdminCode {
		return "系统管理员不允许删除", userBase
	}

	if code == config.UserConfig.GetUserCode(c) {
		return "不能删除自己!", userBase
	}
	err = adminSrv.db.Model(&userBase).Updates(user.User{IsDelete: 1, DeleteTime: time.Now(), UpdateUserCode: config.UserConfig.GetUserCode(c)}).Error
	e := response.CheckErr(err, "Del Updates err")
	if e != nil {
		return "Del Updates err", userBase
	}
	err = adminSrv.db.Where("code = ?", code).First(&userBase).Error
	if err != nil {
		// 处理查询失败的错误
		return err.Error(), userBase
	}
	return nil, userBase
}

// Disable 管理员状态切换
func (adminSrv userService) Disable(c *gin.Context, code string) (msg any, dbData user.User) {
	var userBase user.User
	err := adminSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).Find(&userBase).Error
	if e := response.CheckErr(err, "Disable Find err"); e != nil {
		return "Disable Find err", userBase
	}
	if userBase.ID == 0 {
		return "账号已不存在", userBase
	}
	if code == config.UserConfig.GetUserCode(c) {
		return "不能禁用自己!", userBase
	}
	var isDisable uint8
	if userBase.IsDisable == 0 {
		isDisable = 1
	}
	err = adminSrv.db.Model(&userBase).Updates(map[string]interface{}{
		"is_disable":       isDisable,
		"update_time":      time.Now(),
		"update_user_code": config.UserConfig.GetUserCode(c),
	}).Error
	e := response.CheckErr(err, "Disable Updates err")
	if e != nil {
		return "Disable Updates err", userBase
	}
	err = adminSrv.db.Where("code = ?", code).First(&userBase).Error
	if err != nil {
		// 处理查询失败的错误
		return err.Error(), userBase
	}
	return nil, userBase
}