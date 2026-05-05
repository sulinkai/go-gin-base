package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var StorageGroup = core.Group("/common", newStorageHandler, regStorage)

func newStorageHandler(srv common.ISettingStorageService) *storageHandler {
	return &storageHandler{srv: srv}
}

func regStorage(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *storageHandler) {
		rg.GET("/setting/storage/list", handle.list)
		rg.GET("/setting/storage/detail", handle.detail)
		rg.POST("/setting/storage/edit", handle.edit)
		rg.POST("/setting/storage/change", handle.change)
	})
}

type storageHandler struct {
	srv common.ISettingStorageService
}

// list 存储列表
func (sh storageHandler) list(c *gin.Context) {
	res, err := sh.srv.List(c)
	response.CheckAndRespWithData(c, res, err)
}

// detail 存储详情
func (sh storageHandler) detail(c *gin.Context) {
	var detailReq req.CommonSettingStorageDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := sh.srv.Detail(c, detailReq.Alias)
	response.CheckAndRespWithData(c, res, err)
}

// edit 存储编辑
func (sh storageHandler) edit(c *gin.Context) {
	var editReq req.CommonSettingStorageEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, sh.srv.Edit(c, editReq))
}

// change 存储切换
func (sh storageHandler) change(c *gin.Context) {
	var changeReq req.CommonSettingStorageChangeReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &changeReq)) {
		return
	}
	response.CheckAndResp(c, sh.srv.Change(c, changeReq.Alias, changeReq.Status))
}
