package user

import (
	"fmt"
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserAdminService interface {
	Self(c *gin.Context, userCode string) (res resp.UserAdminSelfResp, e error)
	List(c *gin.Context, page request.PageReq, listReq req.UserAdminListReq) (res response.PageResp, e error)
	Detail(c *gin.Context, code string) (res resp.UserAdminResp, e error)
	Add(c *gin.Context, addReq req.UserAdminAddReq) (e error)
	Edit(c *gin.Context, editReq req.UserAdminEditReq) (e error)
	Update(c *gin.Context, updateReq req.UserAdminUpdateReq, adminCode string) (e error)
	Del(c *gin.Context, code string) (e error)
	Disable(c *gin.Context, id string) (e error)
}

// NewUserAdminService 初始化
func NewUserAdminService(db *gorm.DB, permSrv IUserAdminPermService, roleSrv IUserRoleService, userSrv IUserService) IUserAdminService {
	return &userAdminService{db: db, permSrv: permSrv, roleSrv: roleSrv, userSrv: userSrv}
}

// userAdminService 系统管理员服务实现类
type userAdminService struct {
	db      *gorm.DB
	permSrv IUserAdminPermService
	roleSrv IUserRoleService
	userSrv IUserService
}

// Self 当前管理员
func (adminSrv userAdminService) Self(c *gin.Context, userCode string) (res resp.UserAdminSelfResp, e error) {
	// 管理员信息
	var userAdmin user.UserAdmin
	err := adminSrv.db.Where("user_code = ? AND is_delete = ?", userCode, 0).Limit(1).First(&userAdmin).Error
	if e = response.CheckErrDBNotRecord(err, "账号已不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Self First err"); e != nil {
		return
	}

	var userBase user.User
	err = adminSrv.db.Where("code = ? AND is_delete = ?", userCode, 0).Limit(1).First(&userBase).Error
	if e = response.CheckErrDBNotRecord(err, "账号已不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Self First err"); e != nil {
		return
	}

	// 1. Get role IDs for the user from the join table
	var userRoleUsers []user.UserRoleUser
	err = adminSrv.db.Where("user_code = ?", userCode).Find(&userRoleUsers).Error
	if e = response.CheckErr(err, "Self Find userRoleUsers err"); e != nil {
		return
	}
	// 角色权限
	var auths []string
	var isSupAdmin = false
	var roleCodes []string
	if len(userRoleUsers) > 0 {
		for _, userRoleUser := range userRoleUsers {
			if userRoleUser.RoleCode == config.Config.AdminRoleCode {
				auths = append(auths, "*")
				isSupAdmin = true
				break
			}
			roleCodes = append(roleCodes, userRoleUser.Code)
		}
	}

	if isSupAdmin == false {
		//根据user_code 查询ig_user_role_user 表和ig_user_role表，
		var menuCodes []string
		if menuCodes, e = adminSrv.permSrv.SelectMenuCodesByRoleCodes(roleCodes); e != nil {
			return
		}
		if len(menuCodes) > 0 {
			var menus []user.UserAdminMenu
			err := adminSrv.db.Where(
				"code in ? AND is_disable = ? AND menu_type in ?", menuCodes, 0, []string{"C", "A"}).Order(
				"menu_sort, id").Find(&menus).Error
			if e = response.CheckErr(err, "Self UserAdminMenu Find err"); e != nil {
				return
			}
			if len(menus) > 0 {
				for _, v := range menus {
					auths = append(auths, strings.Trim(v.Perms, " "))
				}
			}
		}
		if len(auths) > 0 {
			auths = append(auths, "")
		}
	} else {
		auths = append(auths, "*")
	}
	var admin resp.UserAdminSelfOneResp
	response.Copy(&admin, userAdmin)
	admin.Dept = userAdmin.DeptCode
	admin.Avatar = util.UrlUtil.ToAbsoluteUrl(userBase.Avatar)
	return resp.UserAdminSelfResp{User: admin, Permissions: auths}, nil
}

// List 管理员列表
func (adminSrv userAdminService) List(c *gin.Context, page request.PageReq, listReq req.UserAdminListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	userTbName := core.DBTableName(&user.User{})
	adminTbName := core.DBTableName(&user.UserAdmin{})
	roleUserTbName := core.DBTableName(&user.UserRoleUser{})
	roleTbName := core.DBTableName(&user.UserRole{})
	deptTbName := core.DBTableName(&user.UserAdminDept{})

	// 使用 GROUP_CONCAT 查询关联的多个角色名称
	selectFields := fmt.Sprintf(
		"%s.*, apps.user_code, apps.dept_code, apps.post_code, %s.name as dept, GROUP_CONCAT(DISTINCT %s.name) as roles, GROUP_CONCAT(DISTINCT %s.code) as role_codes",
		userTbName,
		deptTbName,
		roleTbName,
		roleTbName,
	)

	adminModel := adminSrv.db.Table(adminTbName+" AS apps").
		Where("apps.is_delete = ?", 0).
		Joins(fmt.Sprintf("LEFT JOIN %s ON apps.user_code = %s.code", userTbName, userTbName)).
		Joins(fmt.Sprintf("LEFT JOIN %s ON apps.dept_code = %s.code", deptTbName, deptTbName)).
		Joins(fmt.Sprintf("LEFT JOIN %s ON apps.user_code = %s.user_code", roleUserTbName, roleUserTbName)).
		Joins(fmt.Sprintf("LEFT JOIN %s ON %s.role_code = %s.code", roleTbName, roleUserTbName, roleTbName)).
		Select(selectFields).
		Group(fmt.Sprintf("%s.code", userTbName))
	// 条件
	if listReq.Username != "" {
		adminModel = adminModel.Where("username like ?", "%"+listReq.Username+"%")
	}
	if listReq.Nickname != "" {
		adminModel = adminModel.Where("nickname like ?", "%"+listReq.Nickname+"%")
	}
	if listReq.RoleCode != "" {
		adminModel = adminModel.Where("ig_user_role_user.role_code = ?", listReq.RoleCode)
	}
	// 总数
	var count int64
	err := adminModel.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	// 数据
	var adminResp []resp.UserAdminResp
	err = adminModel.Limit(limit).Offset(offset).Order("id desc, sort desc").Find(&adminResp).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	for i := 0; i < len(adminResp); i++ {
		adminResp[i].Avatar = util.UrlUtil.ToAbsoluteUrl(adminResp[i].Avatar)
		//if adminResp[i].UserCode == config.Config.AdminCode {
		//	adminResp[i].Roles = "系统管理员"
		//}
	}
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    adminResp,
	}, nil
}

// Detail 管理员详细
func (adminSrv userAdminService) Detail(c *gin.Context, code string) (res resp.UserAdminResp, e error) {
	var userBase user.User
	err := adminSrv.db.Where("code = ? AND is_delete = ?", code, 0).Limit(1).First(&userBase).Error
	if e = response.CheckErrDBNotRecord(err, "账号已不存在！"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	// 管理员信息
	var userAdmin user.UserAdmin
	err = adminSrv.db.Where("user_code = ? AND is_delete = ?", code, 0).Limit(1).First(&userAdmin).Error
	if e = response.CheckErr(err, "Detail Second err"); e != nil {
		return
	}
	response.Copy(&res, userBase)
	res.Avatar = util.UrlUtil.ToAbsoluteUrl(res.Avatar)
	res.DeptCode = userAdmin.DeptCode
	res.PostCode = userAdmin.PostCode
	//查询角色表
	var userRoleUsers []user.UserRoleUser
	err = adminSrv.db.Where("user_code = ?", code).Find(&userRoleUsers).Error
	if e = response.CheckErr(err, "Detail Find userRoleUsers err"); e != nil {
		return
	}

	var roleCodes []string
	if len(userRoleUsers) > 0 {
		for _, userRoleUser := range userRoleUsers {
			roleCodes = append(roleCodes, userRoleUser.RoleCode)
		}
		res.RoleCodes = strings.Join(roleCodes, ",")
	}

	return
}

// Add 管理员新增
func (adminSrv userAdminService) Add(c *gin.Context, addReq req.UserAdminAddReq) (e error) {
	// 开启事务
	tx := adminSrv.db.Begin()

	var roleResp resp.UserRoleResp
	//addReq.Role 逗号分隔
	roleCodes := strings.Split(addReq.RoleCodes, ",")
	if len(roleCodes) == 0 {
		tx.Rollback()
		return response.AssertArgumentError.Make("请选择角色！")
	}
	for _, roleCode := range roleCodes {
		if roleResp, e = adminSrv.roleSrv.Detail(c, roleCode); e != nil {
			tx.Rollback()
			return
		}
		if roleResp.IsDisable > 0 {
			tx.Rollback()
			return response.AssertArgumentError.Make("当前角色已被禁用!")
		}
	}

	var userBaseReq req.UserBaseReq
	response.Copy(&userBaseReq, addReq)
	var userBase user.User
	var msg any

	msg, userBase = adminSrv.userSrv.Add(c, userBaseReq)

	if msg != nil {
		tx.Rollback()
		return response.AssertArgumentError.Make(fmt.Sprintf("%v", msg))
	}
	var userAdmin user.UserAdmin
	currUserCode := config.UserConfig.GetUserCode(c)
	//插入
	userAdmin.Code = currUserCode
	userAdmin.UserCode = userBase.Code
	userAdmin.DeptCode = addReq.DeptCode
	userAdmin.PostCode = addReq.PostCode
	userAdmin.UpdateUserCode = currUserCode
	userAdmin.CreateUserCode = currUserCode
	err := tx.Create(&userAdmin).Error
	if e = response.CheckErr(err, "Add Create err"); e != nil {
		tx.Rollback()
		return
	}

	//最后处理插入ig_user_role_user 这个表
	if len(roleCodes) > 0 {
		var userRoleUsers []user.UserRoleUser
		for _, roleCode := range roleCodes {
			userRoleUsers = append(userRoleUsers, user.UserRoleUser{
				UserCode:       userBase.Code,
				RoleCode:       roleCode,
				UpdateUserCode: currUserCode,
				CreateUserCode: currUserCode,
			})
		}
		err = tx.Create(&userRoleUsers).Error
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	tx.Commit()
	return
}

// Edit 管理员编辑
func (adminSrv userAdminService) Edit(c *gin.Context, editReq req.UserAdminEditReq) (e error) {
	// 开启事务
	tx := adminSrv.db.Begin()

	// 检查role
	var roleResp resp.UserRoleResp
	//addReq.Role 逗号分隔
	roleCodes := strings.Split(editReq.RoleCodes, ",")
	if len(roleCodes) == 0 {
		tx.Rollback()
		return response.AssertArgumentError.Make("请选择角色！")
	}
	for _, roleCode := range roleCodes {
		if roleResp, e = adminSrv.roleSrv.Detail(c, roleCode); e != nil {
			tx.Rollback()
			return
		}
		if roleResp.IsDisable > 0 {
			tx.Rollback()
			return response.AssertArgumentError.Make("当前角色已被禁用!")
		}
	}
	var userBaseReq req.UserBaseReq
	response.Copy(&userBaseReq, editReq)
	var msg any // msg 的具体类型，这里假设是 error

	msg, userBase := adminSrv.userSrv.Edit(c, userBaseReq)
	if msg != nil {
		tx.Rollback()
		// 如果出错了，就返回错误
		return response.AssertArgumentError.Make(fmt.Sprintf("%v", msg))
	}
	//更新user_admin表
	var userAdmin user.UserAdmin
	adminMap := map[string]interface{}{
		"dept_code":        editReq.DeptCode,
		"post_code":        editReq.PostCode,
		"update_user_code": config.UserConfig.GetUserCode(c),
	}
	err := tx.Model(&userAdmin).Where("user_code = ?", editReq.Code).Updates(adminMap).Error
	if err != nil {
		tx.Rollback()
		return response.CheckErr(err, "Edit Updates err")
	}

	//最后处理插入ig_user_role_user 这个表，删除之前该用户的数据，重新插入新的。
	err = tx.Where("user_code = ?", userBase.Code).Delete(&user.UserRoleUser{}).Error
	if err != nil {
		tx.Rollback()
		return err
	}
	if len(roleCodes) > 0 {
		var roles []user.UserRole
		err = tx.Where("code in (?)", roleCodes).Find(&roles).Error
		if err != nil {
			tx.Rollback()
			return err
		}
		if len(roles) > 0 {
			currUserCode := config.UserConfig.GetUserCode(c)
			var userRoleUsers []user.UserRoleUser
			for _, v := range roles {
				userRoleUsers = append(userRoleUsers, user.UserRoleUser{
					UserCode:       userBase.Code,
					RoleCode:       v.Code,
					UpdateUserCode: currUserCode,
					CreateUserCode: currUserCode,
				})
			}

			err = tx.Create(&userRoleUsers).Error
			if err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	tx.Commit()
	return
}

// Update 管理员更新
func (adminSrv userAdminService) Update(c *gin.Context, updateReq req.UserAdminUpdateReq, adminCode string) (e error) {

	var adminUser user.UserAdmin
	// 检查id
	err := adminSrv.db.Where("user_code = ? AND is_delete = ?", adminCode, 0).Limit(1).First(&adminUser).Error
	if e = response.CheckErrDBNotRecord(err, "账号不存在了!"); e != nil {
		return
	}

	var userUpdateReq req.UserUpdateReq
	response.Copy(&userUpdateReq, updateReq)
	var msg any // msg 的具体类型，这里假设是 error

	msg, _ = adminSrv.userSrv.Update(c, userUpdateReq, adminCode)
	if msg != nil {
		// 如果出错了，就返回错误
		return response.AssertArgumentError.Make(fmt.Sprintf("%v", msg))
	}
	return
}

// Del 管理员删除
func (adminSrv userAdminService) Del(c *gin.Context, code string) (e error) {
	var userAdmin user.UserAdmin
	err := adminSrv.db.Where("user_code = ? AND is_delete = ?", code, 0).Limit(1).First(&userAdmin).Error
	if e = response.CheckErrDBNotRecord(err, "账号已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Del First err"); e != nil {
		return
	}
	var msg any // msg 的具体类型，这里假设是 error

	msg, _ = adminSrv.userSrv.Del(c, code)
	if msg != nil {
		// 如果出错了，就返回错误
		return response.AssertArgumentError.Make(fmt.Sprintf("%v", msg))
	}
	err = adminSrv.db.Model(&userAdmin).Updates(user.UserAdmin{IsDelete: 1, DeleteTime: time.Now(), UpdateUserCode: config.UserConfig.GetUserCode(c)}).Error
	e = response.CheckErr(err, "Del Updates err")
	return
}

// Disable 管理员状态切换
func (adminSrv userAdminService) Disable(c *gin.Context, code string) (e error) {
	var userAdmin user.UserAdmin
	err := adminSrv.db.Where("user_code = ? AND is_delete = ?", code, 0).Limit(1).Find(&userAdmin).Error
	if e = response.CheckErr(err, "Disable Find err"); e != nil {
		return
	}
	var msg any // msg 的具体类型，这里假设是 error
	msg, _ = adminSrv.userSrv.Disable(c, code)
	if msg != nil {
		// 如果出错了，就返回错误
		return response.AssertArgumentError.Make(fmt.Sprintf("%v", msg))
	}
	return
}