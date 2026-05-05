package user

import (
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"
	"strings"
	"time"

	"github.com/fatih/structs"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserRoleService interface {
	All(c *gin.Context) (res []resp.UserRoleSimpleResp, e error)
	List(c *gin.Context, page request.PageReq) (res response.PageResp, e error)
	Detail(c *gin.Context, code string) (res resp.UserRoleResp, e error)
	Add(c *gin.Context, addReq req.UserRoleAddReq) (e error)
	Edit(c *gin.Context, editReq req.UserRoleEditReq) (e error)
	Del(c *gin.Context, code string) (e error)
}

// NewUserRoleService 初始化
func NewUserRoleService(db *gorm.DB, permSrv IUserAdminPermService) IUserRoleService {
	return &userRoleService{db: db, permSrv: permSrv}
}

// userRoleService 系统角色服务实现类
type userRoleService struct {
	db      *gorm.DB
	permSrv IUserAdminPermService
}

// All 角色所有
func (roleSrv userRoleService) All(c *gin.Context) (res []resp.UserRoleSimpleResp, e error) {
	var roles []user.UserRole
	err := roleSrv.db.Order("sort desc, id desc").Where("is_delete = ?", 0).Find(&roles).Error
	if e = response.CheckErr(err, "All Find err"); e != nil {
		return
	}
	response.Copy(&res, roles)
	return
}

// List 根据角色ID获取菜单ID
func (roleSrv userRoleService) List(c *gin.Context, page request.PageReq) (res response.PageResp, e error) {
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	roleModel := roleSrv.db.Model(&user.UserRole{}).Where("is_delete = ?", 0)
	var count int64
	err := roleModel.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	var roles []user.UserRole
	err = roleModel.Limit(limit).Offset(offset).Order("sort desc, id desc").Find(&roles).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	var roleResp []resp.UserRoleResp
	response.Copy(&roleResp, roles)
	for i := 0; i < len(roleResp); i++ {
		roleResp[i].Menus = []uint{}
		roleResp[i].Member = roleSrv.getMemberCnt(c, roleResp[i].Code)
	}
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    roleResp,
	}, nil
}

// Detail 角色详情
func (roleSrv userRoleService) Detail(c *gin.Context, code string) (res resp.UserRoleResp, e error) {
	var role user.UserRole
	err := roleSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&role).Error
	if e = response.CheckErrDBNotRecord(err, "角色已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, role)
	res.Member = roleSrv.getMemberCnt(c, role.Code)
	//没有被禁用再查询菜单ID
	if role.IsDisable == 0 {
		res.MenuCodes, e = roleSrv.permSrv.SelectMenuCodesByRoleCode(role.Code)
	}
	return
}

// getMemberCnt 根据角色ID获取成员数量
func (roleSrv userRoleService) getMemberCnt(c *gin.Context, code string) (count int64) {
	roleSrv.db.Model(&user.User{}).Where(
		"code = ? AND is_delete = ?", code, 0).Count(&count)
	return
}

// Add 新增角色
func (roleSrv userRoleService) Add(c *gin.Context, addReq req.UserRoleAddReq) (e error) {
	var role user.UserRole
	if r := roleSrv.db.Where("name = ? AND is_delete = ?", strings.Trim(addReq.Name, " "), 0).Limit(1).First(&role); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("角色名称已存在!")
	}
	response.Copy(&role, addReq)
	role.Code = util.GetInstance().Generate32BitStringCode()
	role.UpdateUserCode = config.UserConfig.GetUserCode(c)
	role.CreateUserCode = config.UserConfig.GetUserCode(c)
	role.Name = strings.Trim(addReq.Name, " ")
	// 事务
	err := roleSrv.db.Transaction(func(tx *gorm.DB) error {
		txErr := tx.Create(&role).Error
		var te error
		if te = response.CheckErr(txErr, "Add Create in tx err"); te != nil {
			return te
		}
		te = roleSrv.permSrv.BatchSaveByMenuCodes(role.Code, addReq.MenuCodes, tx)
		return te
	})
	e = response.CheckErr(err, "Add Transaction err")
	return
}

// Edit 编辑角色
func (roleSrv userRoleService) Edit(c *gin.Context, editReq req.UserRoleEditReq) (e error) {
	err := roleSrv.db.Where("code = ? AND is_delete = ?", editReq.Code, 0).Limit(1).First(&user.UserRole{}).Error
	if e = response.CheckErrDBNotRecord(err, "角色已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	var role user.UserRole
	if r := roleSrv.db.Where("code != ? AND name = ? AND is_delete = ?", editReq.Code, strings.Trim(editReq.Name, " "), 0).Limit(1).First(&role); r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("角色名称已存在!")
	}
	role.ID = editReq.ID
	role.Code = editReq.Code
	roleMap := structs.Map(editReq)
	delete(roleMap, "ID")
	delete(roleMap, "Code")
	delete(roleMap, "MenuIds")
	delete(roleMap, "MenuCodes")
	roleMap["Name"] = strings.Trim(editReq.Name, " ")
	roleMap["UpdateUserCode"] = config.UserConfig.GetUserCode(c)
	// 事务
	err = roleSrv.db.Transaction(func(tx *gorm.DB) error {
		txErr := tx.Model(&role).Updates(roleMap).Error
		var te error
		if te = response.CheckErr(txErr, "Edit Updates in tx err"); te != nil {
			return te
		}
		if te = roleSrv.permSrv.BatchDeleteByRoleCode(editReq.Code, tx); te != nil {
			return te
		}
		if te = roleSrv.permSrv.BatchSaveByMenuCodes(editReq.Code, editReq.MenuCodes, tx); te != nil {
			return te
		}
		te = roleSrv.permSrv.CacheRoleMenusByRoleCodes([]string{editReq.Code})
		return te
	})
	e = response.CheckErr(err, "Edit Transaction err")
	return
}

// Del 删除角色
func (roleSrv userRoleService) Del(c *gin.Context, code string) (e error) {
	var role user.UserRole
	err := roleSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&role).Error
	if e = response.CheckErrDBNotRecord(err, "角色已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Del First err"); e != nil {
		return
	}
	//if r := roleSrv.db.Where("role = ? AND is_delete = ?", code, 0).Limit(1).Find(&user.User{}); r.RowsAffected > 0 {
	//	return response.AssertArgumentError.Make("角色已被管理员使用,请先移除!")
	//}
	// 事务
	role.IsDelete = 1
	role.DeleteTime = time.Now()
	role.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = roleSrv.db.Transaction(func(tx *gorm.DB) error {
		txErr := tx.Save(&role).Error
		var te error
		if te = response.CheckErr(txErr, "Del Delete in tx err"); te != nil {
			return te
		}
		if te = roleSrv.permSrv.BatchDeleteByRoleCode(code, tx); te != nil {
			return te
		}
		util.RedisUtil.HDel(config.UserConfig.UserRolesKey, code)
		return nil
	})
	e = response.CheckErr(err, "Del Transaction err")
	return
}
