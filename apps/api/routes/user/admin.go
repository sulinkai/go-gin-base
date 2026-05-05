package user

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/config"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
	"inuang/middleware"
)

var AdminGroup = core.Group("/user", newAdminHandler, regAdmin)

func newAdminHandler(srv user.IUserAdminService) *adminHandler {
	return &adminHandler{srv: srv}
}

func regAdmin(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *adminHandler) {
		rg.GET("/admin/self", handle.self)
		rg.GET("/admin/list", handle.list)
		rg.GET("/admin/detail", handle.detail)
		rg.POST("/admin/add", middleware.RecordLog("管理员新增"), handle.add)
		rg.POST("/admin/edit", middleware.RecordLog("管理员编辑"), handle.edit)
		rg.POST("/admin/upInfo", middleware.RecordLog("管理员更新"), handle.upInfo)
		rg.POST("/admin/del", middleware.RecordLog("管理员删除"), handle.del)
		rg.POST("/admin/disable", middleware.RecordLog("管理员状态切换"), handle.disable)
	})
}

type adminHandler struct {
	srv user.IUserAdminService
}

// self 管理员信息
func (ah adminHandler) self(c *gin.Context) {
	userCode := config.UserConfig.GetUserCode(c)
	res, err := ah.srv.Self(c, userCode)
	response.CheckAndRespWithData(c, res, err)
}

// list 管理员列表
func (ah adminHandler) list(c *gin.Context) {
	var page request.PageReq
	var listReq req.UserAdminListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	res, err := ah.srv.List(c, page, listReq)
	response.CheckAndRespWithData(c, res, err)
}

// detail 管理员详细
func (ah adminHandler) detail(c *gin.Context) {
	var detailReq req.UserAdminDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := ah.srv.Detail(c, detailReq.Code)
	response.CheckAndRespWithData(c, res, err)
}

// add 管理员新增
func (ah adminHandler) add(c *gin.Context) {
	var addReq req.UserAdminAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, ah.srv.Add(c, addReq))
}

// edit 管理员编辑
func (ah adminHandler) edit(c *gin.Context) {
	var editReq req.UserAdminEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, ah.srv.Edit(c, editReq))
}

// upInfo 管理员更新
func (ah adminHandler) upInfo(c *gin.Context) {
	var updateReq req.UserAdminUpdateReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &updateReq)) {
		return
	}
	response.CheckAndResp(c, ah.srv.Update(
		c, updateReq, config.UserConfig.GetUserCode(c)))
}

// del 管理员删除
func (ah adminHandler) del(c *gin.Context) {
	var delReq req.UserAdminDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, ah.srv.Del(c, delReq.Code))
}

// disable 管理员状态切换
func (ah adminHandler) disable(c *gin.Context) {
	var disableReq req.UserAdminDisableReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &disableReq)) {
		return
	}
	response.CheckAndResp(c, ah.srv.Disable(c, disableReq.Code))
}
