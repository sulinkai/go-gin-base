package user

import (
	"inuang/middleware"
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var RoleGroup = core.Group("/user", newRoleHandler, regRole)

func newRoleHandler(srv user.IUserRoleService) *roleHandler {
	return &roleHandler{srv: srv}
}

func regRole(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *roleHandler) {
		rg.GET("/role/all", handle.all)
		rg.GET("/role/list", middleware.RecordLog("角色列表"), handle.list)
		rg.GET("/role/detail", middleware.RecordLog("角色详情"), handle.detail)
		rg.POST("/role/add", middleware.RecordLog("角色新增"), handle.add)
		rg.POST("/role/edit", middleware.RecordLog("角色编辑"), handle.edit)
		rg.POST("/role/del", middleware.RecordLog("角色删除"), handle.del)
	})
}

type roleHandler struct {
	srv user.IUserRoleService
}

// all 角色所有
func (rh roleHandler) all(c *gin.Context) {
	res, err := rh.srv.All(c)
	response.CheckAndRespWithData(c, res, err)
}

// list 角色列表
func (rh roleHandler) list(c *gin.Context) {
	var page request.PageReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	res, err := rh.srv.List(c, page)
	response.CheckAndRespWithData(c, res, err)
}

// detail 角色详情
func (rh roleHandler) detail(c *gin.Context) {
	var detailReq req.UserRoleDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := rh.srv.Detail(c, detailReq.Code)
	response.CheckAndRespWithData(c, res, err)
}

// add 新增角色
func (rh roleHandler) add(c *gin.Context) {
	var addReq req.UserRoleAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, rh.srv.Add(c, addReq))
}

// edit 编辑角色
func (rh roleHandler) edit(c *gin.Context) {
	var editReq req.UserRoleEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, rh.srv.Edit(c, editReq))
}

// del 删除角色
func (rh roleHandler) del(c *gin.Context) {
	var delReq req.UserRoleDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, rh.srv.Del(c, delReq.Code))
}
