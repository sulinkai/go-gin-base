package user

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var DeptGroup = core.Group("/user", newDeptHandler, regDept)

func newDeptHandler(srv user.IUserAdminDeptService) *deptHandler {
	return &deptHandler{srv: srv}
}

func regDept(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *deptHandler) {
		rg.GET("/dept/all", handle.all)
		rg.GET("/dept/list", handle.list)
		rg.GET("/dept/detail", handle.detail)
		rg.POST("/dept/add", handle.add)
		rg.POST("/dept/edit", handle.edit)
		rg.POST("/dept/del", handle.del)
	})
}

type deptHandler struct {
	srv user.IUserAdminDeptService
}

// all 部门所有
func (dh deptHandler) all(c *gin.Context) {
	res, err := dh.srv.All(c)
	response.CheckAndRespWithData(c, res, err)
}

// list 部门列表
func (dh deptHandler) list(c *gin.Context) {
	var listReq req.UserAdminDeptListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	res, err := dh.srv.List(c, listReq)
	response.CheckAndRespWithData(c, res, err)
}

// detail 部门详情
func (dh deptHandler) detail(c *gin.Context) {
	var detailReq req.UserAdminDeptDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := dh.srv.Detail(c, detailReq.Code)
	response.CheckAndRespWithData(c, res, err)
}

// add 部门新增
func (dh deptHandler) add(c *gin.Context) {
	var addReq req.UserAdminDeptAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, dh.srv.Add(c, addReq))
}

// edit 部门编辑
func (dh deptHandler) edit(c *gin.Context) {
	var editReq req.UserAdminDeptEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, dh.srv.Edit(c, editReq))
}

// del 部门删除
func (dh deptHandler) del(c *gin.Context) {
	var delReq req.UserAdminDeptDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, dh.srv.Del(c, delReq.Code))
}
