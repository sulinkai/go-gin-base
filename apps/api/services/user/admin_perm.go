package user

import (
	"inuang/apps/api/models/user"
	"inuang/config"
	"inuang/core/response"
	"inuang/util"
	"strings"

	"gorm.io/gorm"
)

type IUserAdminPermService interface {
	SelectMenuIdsByRoleId(roleId uint) (menuIds []uint, e error)
	SelectMenuCodesByRoleCode(roleCode string) (menuCodes []string, e error)
	SelectMenuIdsByRoleIds(roleIds []uint) (menuIds []uint, e error)
	SelectMenuCodesByRoleCodes(roleCodes []string) (menuCodes []string, e error)
	CacheRoleMenusByRoleId(roleId uint) (e error)
	CacheRoleMenusByRoleIds(roleIds []uint) (e error) // 新增方法声明
	CacheRoleMenusByRoleCodes(roleCodes []string) (e error)
	BatchSaveByMenuIds(roleId uint, menuIds string, db *gorm.DB) (e error)
	BatchSaveByMenuCodes(roleCode string, menuCodes string, db *gorm.DB) (e error)
	BatchDeleteByRoleId(roleId uint, db *gorm.DB) (e error)
	BatchDeleteByRoleCode(roleCode string, db *gorm.DB) (e error)
	BatchDeleteByMenuId(menuId uint) (e error)
	BatchDeleteByMenuCode(menuCode string) (e error)
}

// NewUserAdminPermService 初始化
func NewUserAdminPermService(db *gorm.DB) IUserAdminPermService {
	return &userAdminPermService{db: db}
}

// userAdminPermService 系统权限服务实现类
type userAdminPermService struct {
	db *gorm.DB
}

// SelectMenuIdsByRoleId 根据角色ID获取菜单ID
func (permSrv userAdminPermService) SelectMenuIdsByRoleId(roleId uint) (menuIds []uint, e error) {
	// 首先验证角色是否存在且未禁用（保持原有逻辑）
	var role user.UserRole
	err := permSrv.db.Where("id = ? AND is_disable = ?", roleId, 0).Limit(1).First(&role).Error
	if e = response.CheckErr(err, "SelectMenuIdsByRoleId First err"); e != nil {
		return []uint{}, e
	}

	// 调用批量方法，将单个角色ID包装成切片
	return permSrv.SelectMenuIdsByRoleIds([]uint{roleId})
}

// SelectMenuCodesByRoleCode 根据角色ID获取菜单ID
func (permSrv userAdminPermService) SelectMenuCodesByRoleCode(roleCode string) (menuCodes []string, e error) {
	// 首先验证角色是否存在且未禁用（保持原有逻辑）
	var role user.UserRole
	err := permSrv.db.Where("code = ? AND is_disable = ?", roleCode, 0).Limit(1).First(&role).Error
	if e = response.CheckErr(err, "SelectMenuCodesByRoleCode First err"); e != nil {
		return []string{}, e
	}

	// 调用批量方法，将单个角色ID包装成切片
	return permSrv.SelectMenuCodesByRoleCodes([]string{roleCode})
}

// SelectMenuCodesByRoleCodes 根据多个角色ID获取菜单ID
func (permSrv userAdminPermService) SelectMenuCodesByRoleCodes(roleCodes []string) (menuCodes []string, e error) {
	if len(roleCodes) == 0 {
		return []string{}, nil
	}

	var roles []user.UserRole
	err := permSrv.db.Where("code IN ? AND is_disable = ?", roleCodes, 0).Find(&roles).Error
	if e = response.CheckErr(err, "SelectMenuCodesByRoleCodes Find roles err"); e != nil {
		return []string{}, e
	}

	if len(roles) == 0 {
		return []string{}, nil
	}

	// 提取角色code
	var roleCodeList []string
	for _, role := range roles {
		roleCodeList = append(roleCodeList, role.Code)
	}

	// 获取所有相关权限
	var perms []user.UserAdminPerm
	err = permSrv.db.Where("role_code IN ?", roleCodeList).Find(&perms).Error
	if e = response.CheckErr(err, "SelectMenuCodesByRoleCodes Find perms err"); e != nil {
		return []string{}, e
	}

	// 去重菜单ID
	menuCodeMap := make(map[string]bool)
	for _, perm := range perms {
		menuCodeMap[perm.MenuCode] = true
	}

	for menuCode := range menuCodeMap {
		menuCodes = append(menuCodes, menuCode)
	}

	return
}

// SelectMenuIdsByRoleIds 根据多个角色ID获取菜单ID
func (permSrv userAdminPermService) SelectMenuIdsByRoleIds(roleIds []uint) (menuIds []uint, e error) {
	//if len(roleIds) == 0 {
	//	return []uint{}, nil
	//}
	//
	//var roles []user.UserRole
	//err := permSrv.db.Where("id IN ? AND is_disable = ?", roleIds, 0).Find(&roles).Error
	//if e = response.CheckErr(err, "SelectMenuIdsByRoleIds Find roles err"); e != nil {
	//	return []uint{}, e
	//}
	//
	//if len(roles) == 0 {
	//	return []uint{}, nil
	//}
	//
	//// 提取角色ID
	//var roleIdList []uint
	//for _, role := range roles {
	//	roleIdList = append(roleIdList, role.ID)
	//}
	//
	//// 获取所有相关权限
	//var perms []user.UserAdminPerm
	//err = permSrv.db.Where("role_id IN ?", roleIdList).Find(&perms).Error
	//if e = response.CheckErr(err, "SelectMenuIdsByRoleIds Find perms err"); e != nil {
	//	return []uint{}, e
	//}
	//
	//// 去重菜单ID
	//menuIdMap := make(map[uint]bool)
	//for _, perm := range perms {
	//	menuIdMap[perm.MenuId] = true
	//}
	//
	//for menuId := range menuIdMap {
	//	menuIds = append(menuIds, menuId)
	//}

	return
}

// CacheRoleMenusByRoleCodes 批量缓存多个角色的菜单权限
func (permSrv userAdminPermService) CacheRoleMenusByRoleCodes(roleCodes []string) (e error) {
	if len(roleCodes) == 0 {
		return nil
	}

	// 1. 批量获取所有角色的权限信息
	var perms []user.UserAdminPerm
	err := permSrv.db.Where("role_code IN ?", roleCodes).Find(&perms).Error
	if e = response.CheckErr(err, "CacheRoleMenusByRoleCodes Find perms err"); e != nil {
		return
	}

	if len(perms) == 0 {
		// 如果没有权限信息，为每个角色设置空缓存
		for _, roleCode := range roleCodes {
			util.RedisUtil.HSet(config.UserConfig.UserRolesKey, roleCode, "", 0)
		}
		return nil
	}

	// 2. 按角色code分组权限信息
	rolePermsMap := make(map[string][]string)
	for _, perm := range perms {
		rolePermsMap[perm.RoleCode] = append(rolePermsMap[perm.RoleCode], perm.MenuCode)
	}

	// 3. 提取所有唯一的菜单code
	var allMenuCodes []string
	menuCodeMap := make(map[string]bool)
	for _, menuCodes := range rolePermsMap {
		for _, menuCode := range menuCodes {
			if !menuCodeMap[menuCode] {
				menuCodeMap[menuCode] = true
				allMenuCodes = append(allMenuCodes, menuCode)
			}
		}
	}

	// 4. 批量获取所有菜单信息
	var menus []user.UserAdminMenu
	err = permSrv.db.Where(
		"is_disable = ? and code in ? and menu_type in ?", 0, allMenuCodes, []string{"C", "A"}).Order(
		"menu_sort, code").Find(&menus).Error
	if e = response.CheckErr(err, "CacheRoleMenusByRoleCodes Find menus err"); e != nil {
		return
	}

	// 5. 按菜单Code分组菜单信息
	menuMap := make(map[string]user.UserAdminMenu)
	for _, menu := range menus {
		menuMap[menu.Code] = menu
	}

	// 6. 为每个角色构建权限列表并缓存
	for _, roleCode := range roleCodes {
		var menuArray []string
		if menuCodes, ok := rolePermsMap[roleCode]; ok {
			for _, menuCode := range menuCodes {
				if menu, exists := menuMap[menuCode]; exists && menu.Perms != "" {
					menuArray = append(menuArray, strings.Trim(menu.Perms, ""))
				}
			}
		}
		// 缓存角色权限
		util.RedisUtil.HSet(config.UserConfig.UserRolesKey, roleCode, strings.Join(menuArray, ","), 0)
	}

	return nil
}

// CacheRoleMenusByRoleId 缓存角色菜单
func (permSrv userAdminPermService) CacheRoleMenusByRoleId(roleId uint) (e error) {
	// 调用批量处理方法，将单个角色ID包装成切片
	return permSrv.CacheRoleMenusByRoleIds([]uint{roleId})
}

// CacheRoleMenusByRoleIds 批量缓存多个角色的菜单权限
func (permSrv userAdminPermService) CacheRoleMenusByRoleIds(roleIds []uint) (e error) {
	//if len(roleIds) == 0 {
	//	return nil
	//}
	//
	//// 1. 批量获取所有角色的权限信息
	//var perms []user.UserAdminPerm
	//err := permSrv.db.Where("role_id IN ?", roleIds).Find(&perms).Error
	//if e = response.CheckErr(err, "CacheRoleMenusByRoleIds Find perms err"); e != nil {
	//	return
	//}
	//
	//if len(perms) == 0 {
	//	// 如果没有权限信息，为每个角色设置空缓存
	//	for _, roleId := range roleIds {
	//		util.RedisUtil.HSet(config.UserConfig.UserRolesKey, strconv.FormatUint(uint64(roleId), 10), "", 0)
	//	}
	//	return nil
	//}
	//
	//// 2. 按角色ID分组权限信息
	//rolePermsMap := make(map[uint][]uint)
	//for _, perm := range perms {
	//	rolePermsMap[perm.RoleId] = append(rolePermsMap[perm.RoleId], perm.MenuId)
	//}
	//
	//// 3. 提取所有唯一的菜单ID
	//var allMenuIds []uint
	//menuIdMap := make(map[uint]bool)
	//for _, menuIds := range rolePermsMap {
	//	for _, menuId := range menuIds {
	//		if !menuIdMap[menuId] {
	//			menuIdMap[menuId] = true
	//			allMenuIds = append(allMenuIds, menuId)
	//		}
	//	}
	//}
	//
	//// 4. 批量获取所有菜单信息
	//var menus []user.UserAdminMenu
	//err = permSrv.db.Where(
	//	"is_disable = ? and id in ? and menu_type in ?", 0, allMenuIds, []string{"C", "A"}).Order(
	//	"menu_sort, id").Find(&menus).Error
	//if e = response.CheckErr(err, "CacheRoleMenusByRoleIds Find menus err"); e != nil {
	//	return
	//}
	//
	//// 5. 按菜单ID分组菜单信息
	//menuMap := make(map[uint]user.UserAdminMenu)
	//for _, menu := range menus {
	//	menuMap[menu.ID] = menu
	//}
	//
	//// 6. 为每个角色构建权限列表并缓存
	//for _, roleId := range roleIds {
	//	var menuArray []string
	//	if menuIds, ok := rolePermsMap[roleId]; ok {
	//		for _, menuId := range menuIds {
	//			if menu, exists := menuMap[menuId]; exists && menu.Perms != "" {
	//				menuArray = append(menuArray, strings.Trim(menu.Perms, ""))
	//			}
	//		}
	//	}
	//	// 缓存角色权限
	//	util.RedisUtil.HSet(config.UserConfig.UserRolesKey, strconv.FormatUint(uint64(roleId), 10), strings.Join(menuArray, ","), 0)
	//}
	//
	return nil
}

// BatchSaveByMenuCodes 批量写入角色菜单
func (permSrv userAdminPermService) BatchSaveByMenuCodes(roleCode string, menuCodes string, db *gorm.DB) (e error) {
	if menuCodes == "" {
		return
	}
	if db == nil {
		db = permSrv.db
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		var perms []user.UserAdminPerm
		for _, menuCode := range strings.Split(menuCodes, ",") {
			code := util.GetInstance().Generate32BitStringCode()
			perms = append(perms, user.UserAdminPerm{Code: code, RoleCode: roleCode, MenuCode: menuCode})
		}
		txErr := tx.Create(&perms).Error
		var te error
		te = response.CheckErr(txErr, "BatchSaveByMenuCodes Create in tx err")
		return te
	})
	e = response.CheckErr(err, "BatchSaveByMenuCodes Transaction err")
	return
}

// BatchSaveByMenuIds 批量写入角色菜单
func (permSrv userAdminPermService) BatchSaveByMenuIds(roleId uint, menuIds string, db *gorm.DB) (e error) {
	//if menuIds == "" {
	//	return
	//}
	//if db == nil {
	//	db = permSrv.db
	//}
	//err := db.Transaction(func(tx *gorm.DB) error {
	//	var perms []user.UserAdminPerm
	//	for _, menuIdStr := range strings.Split(menuIds, ",") {
	//		menuId, _ := strconv.ParseUint(menuIdStr, 10, 32)
	//		perms = append(perms, user.UserAdminPerm{ID: util.ToolsUtil.MakeUuid(), RoleId: roleId, MenuId: uint(menuId)})
	//	}
	//	txErr := tx.Create(&perms).Error
	//	var te error
	//	te = response.CheckErr(txErr, "BatchSaveByMenuIds Create in tx err")
	//	return te
	//})
	//e = response.CheckErr(err, "BatchSaveByMenuIds Transaction err")
	return
}

// BatchDeleteByRoleId 批量删除角色菜单(根据角色ID)
func (permSrv userAdminPermService) BatchDeleteByRoleId(roleId uint, db *gorm.DB) (e error) {
	if db == nil {
		db = permSrv.db
	}
	err := db.Delete(&user.UserAdminPerm{}, "role_id = ?", roleId).Error
	e = response.CheckErr(err, "BatchDeleteByRoleId Delete err")
	return
}

// BatchDeleteByRoleId 批量删除角色菜单(根据角色ID)
func (permSrv userAdminPermService) BatchDeleteByRoleCode(roleCode string, db *gorm.DB) (e error) {
	if db == nil {
		db = permSrv.db
	}
	err := db.Delete(&user.UserAdminPerm{}, "role_code = ?", roleCode).Error
	e = response.CheckErr(err, "BatchDeleteByRoleCode Delete err")
	return
}

// BatchDeleteByMenuId 批量删除角色菜单(根据菜单ID)
func (permSrv userAdminPermService) BatchDeleteByMenuId(menuId uint) (e error) {
	err := permSrv.db.Delete(&user.UserAdminPerm{}, "menu_id = ?", menuId).Error
	e = response.CheckErr(err, "BatchDeleteByMenuId Delete err")
	return
}

// BatchDeleteByMenuId 批量删除角色菜单(根据菜单ID)
func (permSrv userAdminPermService) BatchDeleteByMenuCode(menuCode string) (e error) {
	err := permSrv.db.Delete(&user.UserAdminPerm{}, "menu_code = ?", menuCode).Error
	e = response.CheckErr(err, "BatchDeleteByMenuCode Delete err")
	return
}
