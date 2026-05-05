package services

import (
	serviceBusinesses "inuang/apps/api/services/businesses"
	common "inuang/apps/api/services/common"
	user "inuang/apps/api/services/user"
)

var InitFunctions = []interface{}{
	// common
	common.NewAlbumService,
	common.NewIndexService,
	common.NewUploadService,
	// setting
	common.NewSettingCopyrightService,
	common.NewSettingDictDataService,
	common.NewSettingDictTypeService,
	common.NewSettingProtocolService,
	common.NewSettingStorageService,
	common.NewSettingWebsiteService,
	// user
	user.NewUserService,
	user.NewUserAdminService,
	user.NewUserAdminDeptService,
	user.NewUserAdminMenuService,
	user.NewUserAdminPermService,
	user.NewUserAdminPostService,
	user.NewUserRoleService,
	user.NewUserRoleUserService,
	user.NewUserLoginService,
	user.NewUserLogsServer,

	//businesses

	serviceBusinesses.NewCheckCheckpassService,
}
