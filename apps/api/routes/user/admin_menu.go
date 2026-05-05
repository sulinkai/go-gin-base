package user

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/config"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var MenuGroup = core.Group("/user", newMenuHandler, regMenu)

func newMenuHandler(srv user.IUserAdminMenuService, srvRoleUser user.IUserRoleUserService) *menuHandler {
	return &menuHandler{srv: srv, srvRoleUser: srvRoleUser}
}

func regMenu(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *menuHandler) {
		rg.GET("/menu/route", handle.route)
		rg.GET("/menu/list", handle.list)
		rg.GET("/menu/detail", handle.detail)
		rg.POST("/menu/add", handle.add)
		rg.POST("/menu/edit", handle.edit)
		rg.POST("/menu/del", handle.del)
	})
}

type menuHandler struct {
	srv         user.IUserAdminMenuService
	srvRoleUser user.IUserRoleUserService
}

// route 菜单路由
func (mh menuHandler) route(c *gin.Context) {
	adminCode := config.UserConfig.GetUserCode(c)
	//查询adminCode的角色codes
	roleCodes, _ := mh.srvRoleUser.GetRoleCodesByUserCode(c, adminCode)

	if len(roleCodes) == 0 && adminCode != config.Config.AdminCode {
		response.CheckAndRespWithData(c, []interface{}{}, nil)
		return
	}
	res, err := mh.srv.SelectMenuByRoleCodes(c, roleCodes)
	response.CheckAndRespWithData(c, res, err)
}

// list 菜单列表
func (mh menuHandler) list(c *gin.Context) {
	res, err := mh.srv.List(c)
	response.CheckAndRespWithData(c, res, err)
}

// detail 菜单详情
func (mh menuHandler) detail(c *gin.Context) {
	var detailReq req.UserAdminMenuDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := mh.srv.Detail(c, detailReq.Code)
	response.CheckAndRespWithData(c, res, err)
}

// add 新增菜单
func (mh menuHandler) add(c *gin.Context) {
	var addReq req.UserAdminMenuAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, mh.srv.Add(c, addReq))
}

// edit 编辑菜单
func (mh menuHandler) edit(c *gin.Context) {
	var editReq req.UserAdminMenuEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, mh.srv.Edit(c, editReq))
}

// del 删除菜单
func (mh menuHandler) del(c *gin.Context) {
	var delReq req.UserAdminMenuDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, mh.srv.Del(c, delReq.Code))
}
