package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var DictTypeGroup = core.Group("/common", newDictTypeHandler, regDictType)

func newDictTypeHandler(srv common.ISettingDictTypeService) *dictTypeHandler {
	return &dictTypeHandler{srv: srv}
}

func regDictType(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *dictTypeHandler) {
		rg.GET("/setting/dict/type/all", handle.all)
		rg.GET("/setting/dict/type/list", handle.list)
		rg.GET("/setting/dict/type/detail", handle.detail)
		rg.POST("/setting/dict/type/add", handle.add)
		rg.POST("/setting/dict/type/edit", handle.edit)
		rg.POST("/setting/dict/type/del", handle.del)
	})
}

type dictTypeHandler struct {
	srv common.ISettingDictTypeService
}

// all 字典类型所有
func (dth dictTypeHandler) all(c *gin.Context) {
	res, err := dth.srv.All(c)
	response.CheckAndRespWithData(c, res, err)
}

// list 字典类型列表
func (dth dictTypeHandler) list(c *gin.Context) {
	var page request.PageReq
	var listReq req.CommonSettingDictTypeListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	res, err := dth.srv.List(c, page, listReq)
	response.CheckAndRespWithData(c, res, err)
}

// detail 字典类型详情
func (dth dictTypeHandler) detail(c *gin.Context) {
	var detailReq req.CommonSettingDictTypeDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := dth.srv.Detail(c, detailReq.ID)
	response.CheckAndRespWithData(c, res, err)
}

// detail 字典类型新增
func (dth dictTypeHandler) add(c *gin.Context) {
	var addReq req.CommonSettingDictTypeAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, dth.srv.Add(c, addReq))
}

// edit 字典类型编辑
func (dth dictTypeHandler) edit(c *gin.Context) {
	var editReq req.CommonSettingDictTypeEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, dth.srv.Edit(c, editReq))
}

// del 字典类型删除
func (dth dictTypeHandler) del(c *gin.Context) {
	var delReq req.CommonSettingDictTypeDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, dth.srv.Del(c, delReq))
}
