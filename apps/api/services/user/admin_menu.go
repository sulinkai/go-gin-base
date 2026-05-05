package user

import (
	"inuang/apps/api/models/user"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/schemas/resp"
	"inuang/config"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type IUserAdminMenuService interface {
	SelectMenuByRoleId(c *gin.Context, roleId uint) (mapList []interface{}, e error)
	SelectMenuByRoleIds(c *gin.Context, roleIds []uint) (mapList []interface{}, e error)
	SelectMenuByRoleCodes(c *gin.Context, roleCodes []string) (mapList []interface{}, e error)
	List(c *gin.Context) (res []interface{}, e error)
	Detail(c *gin.Context, code string) (res resp.UserAdminMenuResp, e error)
	Add(c *gin.Context, addReq req.UserAdminMenuAddReq) (e error)
	Edit(c *gin.Context, editReq req.UserAdminMenuEditReq) (e error)
	Del(c *gin.Context, code string) (e error)
}

// NewUserAdminMenuService 初始化
func NewUserAdminMenuService(db *gorm.DB, permSrv IUserAdminPermService) IUserAdminMenuService {
	return &userAdminMenuService{db: db, permSrv: permSrv}
}

// userAdminMenuService 系统菜单服务实现类
type userAdminMenuService struct {
	db      *gorm.DB
	permSrv IUserAdminPermService
}

// SelectMenuByRoleId 根据角色ID获取菜单
func (menuSrv userAdminMenuService) SelectMenuByRoleId(c *gin.Context, roleId uint) (mapList []interface{}, e error) {
	return menuSrv.SelectMenuByRoleIds(c, []uint{roleId})
}

func (menuSrv userAdminMenuService) SelectMenuByRoleCodes(c *gin.Context, roleCodes []string) (mapList []interface{}, e error) {
	adminCode := config.UserConfig.GetUserCode(c)
	var menuCodes []string
	if menuCodes, e = menuSrv.permSrv.SelectMenuCodesByRoleCodes(roleCodes); e != nil {
		return
	}
	if len(menuCodes) == 0 {
		menuCodes = []string{""}
	}
	chain := menuSrv.db.Where("menu_type in ? AND is_disable = ?", []string{"M", "C"}, 0)
	if adminCode != config.Config.AdminCode {
		chain = chain.Where("code in ?", menuCodes)
	}
	var menus []user.UserAdminMenu
	err := chain.Order("menu_sort desc, id").Find(&menus).Error
	if e = response.CheckErr(err, "SelectMenuByRoleCodes Find err"); e != nil {
		return
	}
	var menuResps []resp.UserAdminMenuResp
	response.Copy(&menuResps, menus)
	mapList = util.ArrayUtil.ListToTree(
		util.ConvertUtil.StructsToMaps(menuResps), "code", "parentCode", "children")
	return
}

// SelectMenuByRoleIds 根据多个角色ID获取菜单
func (menuSrv userAdminMenuService) SelectMenuByRoleIds(c *gin.Context, roleIds []uint) (mapList []interface{}, e error) {
	adminId := config.UserConfig.GetUserId(c)
	var menuIds []uint
	if menuIds, e = menuSrv.permSrv.SelectMenuIdsByRoleIds(roleIds); e != nil {
		return
	}
	if len(menuIds) == 0 {
		menuIds = []uint{0}
	}
	chain := menuSrv.db.Where("menu_type in ? AND is_disable = ?", []string{"M", "C"}, 0)
	if adminId != config.UserConfig.SuperAdminId {
		chain = chain.Where("id in ?", menuIds)
	}
	var menus []user.UserAdminMenu
	err := chain.Order("menu_sort desc, id").Find(&menus).Error
	if e = response.CheckErr(err, "SelectMenuByRoleIds Find err"); e != nil {
		return
	}
	var menuResps []resp.UserAdminMenuResp
	response.Copy(&menuResps, menus)
	mapList = util.ArrayUtil.ListToTree(
		util.ConvertUtil.StructsToMaps(menuResps), "id", "pid", "children")
	return
}

// List 菜单列表
func (menuSrv userAdminMenuService) List(c *gin.Context) (res []interface{}, e error) {
	var menus []user.UserAdminMenu
	err := menuSrv.db.Order("menu_sort desc, id").Find(&menus).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	var menuResps []resp.UserAdminMenuResp
	response.Copy(&menuResps, menus)
	return util.ArrayUtil.ListToTree(
		util.ConvertUtil.StructsToMaps(menuResps), "code", "parentCode", "children"), nil
}

// Detail 菜单详情
func (menuSrv userAdminMenuService) Detail(c *gin.Context, code string) (res resp.UserAdminMenuResp, e error) {
	var menu user.UserAdminMenu
	err := menuSrv.db.Where("code = ?", code).Limit(1).First(&menu).Error
	if e = response.CheckErrDBNotRecord(err, "菜单已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, menu)
	return
}

// Add 新增菜单
func (menuSrv userAdminMenuService) Add(c *gin.Context, addReq req.UserAdminMenuAddReq) (e error) {
	var menu user.UserAdminMenu
	response.Copy(&menu, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
	menu.CreateUserCode = adminCode
	menu.UpdateUserCode = adminCode
	menu.Code = util.GetInstance().Generate32BitStringCode()
	err := menuSrv.db.Create(&menu).Error
	if e = response.CheckErr(err, "Add Create err"); e != nil {
		return
	}
	util.RedisUtil.Del(config.UserConfig.UserRolesKey)
	return
}

// Edit 更新菜单
func (menuSrv userAdminMenuService) Edit(c *gin.Context, editReq req.UserAdminMenuEditReq) (e error) {
	var menu user.UserAdminMenu
	err := menuSrv.db.Where("code = ?", editReq.Code).Limit(1).First(&menu).Error
	if e = response.CheckErrDBNotRecord(err, "菜单已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	updateMap := map[string]interface{}{
		"parent_code":      editReq.ParentCode,
		"menu_type":        editReq.MenuType,
		"menu_name":        editReq.MenuName,
		"menu_icon":        editReq.MenuIcon,
		"menu_sort":        editReq.MenuSort,
		"perms":            editReq.Perms,
		"paths":            editReq.Paths,
		"component":        editReq.Component,
		"selected":         editReq.Selected,
		"params":           editReq.Params,
		"is_cache":         editReq.IsCache,
		"is_show":          editReq.IsShow,
		"is_disable":       editReq.IsDisable,
		"update_user_code": config.UserConfig.GetUserCode(c),
	}
	err = menuSrv.db.Model(&menu).Where("code = ?", editReq.Code).Updates(updateMap).Error
	if e = response.CheckErr(err, "Edit Updates err"); e != nil {
		return
	}
	util.RedisUtil.Del(config.UserConfig.UserRolesKey)
	return
}

// Del 删除菜单
// Del 删除菜单
func (menuSrv userAdminMenuService) Del(c *gin.Context, code string) (e error) {
	var menu user.UserAdminMenu
	err := menuSrv.db.Where("code = ?", code).Limit(1).First(&menu).Error
	if e = response.CheckErrDBNotRecord(err, "菜单已不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Delete First err"); e != nil {
		return
	}
	r := menuSrv.db.Where("parent_code = ?", code).Limit(1).Find(&user.UserAdminMenu{})
	err = r.Error
	if e = response.CheckErr(err, "Delete Find by parent_code err"); e != nil {
		return
	}
	if r.RowsAffected > 0 {
		return response.AssertArgumentError.Make("请先删除子菜单再操作！")
	}
	err = menuSrv.db.Delete(&menu).Error
	e = response.CheckErr(err, "Delete Delete err")
	return
}
