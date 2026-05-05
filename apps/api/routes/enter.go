package routes

import (
	routesBusinesses "inuang/apps/api/routes/businesses"
	common "inuang/apps/api/routes/common"
	"inuang/apps/api/routes/monitor"
	"inuang/apps/api/routes/user"
	"inuang/core"
)

var InitRouters = []*core.GroupBase{
	// common
	common.AlbumGroup,
	common.IndexGroup,
	common.UploadGroup,
	common.CopyrightGroup,
	common.DictDataGroup,
	common.DictTypeGroup,
	common.ProtocolGroup,
	common.StorageGroup,
	common.WebsiteGroup,
	// monitor
	monitor.MonitorGroup,
	// user
	user.AdminGroup,
	user.DeptGroup,
	user.UserLogGroup,
	user.LoginGroup,
	user.MenuGroup,
	user.PostGroup,
	user.RoleGroup,

	//businesses
	routesBusinesses.CheckCheckpassGroup,
}
