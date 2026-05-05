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

var DictDataGroup = core.Group("/common", newDictDataHandler, regDictData)

func newDictDataHandler(srv common.ISettingDictDataService) *dictDataHandler {
	return &dictDataHandler{srv: srv}
}

func regDictData(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *dictDataHandler) {
		rg.GET("/setting/dict/data/all", handle.all)
		rg.GET("/setting/dict/data/list", handle.list)
		rg.GET("/setting/dict/data/detail", handle.detail)
		rg.POST("/setting/dict/data/add", handle.add)
		rg.POST("/setting/dict/data/edit", handle.edit)
		rg.POST("/setting/dict/data/del", handle.del)
	})
}

type dictDataHandler struct {
	srv common.ISettingDictDataService
}

// all 字典数据所有
func (ddh dictDataHandler) all(c *gin.Context) {
	var allReq req.CommonSettingDictDataListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &allReq)) {
		return
	}
	res, err := ddh.srv.All(c, allReq)
	response.CheckAndRespWithData(c, res, err)
}

// list 字典数据列表
func (ddh dictDataHandler) list(c *gin.Context) {
	var page request.PageReq
	var listReq req.CommonSettingDictDataListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	res, err := ddh.srv.List(c, page, listReq)
	response.CheckAndRespWithData(c, res, err)
}

// detail 字典数据详情
func (ddh dictDataHandler) detail(c *gin.Context) {
	var detailReq req.CommonSettingDictDataDetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := ddh.srv.Detail(c, detailReq.ID)
	response.CheckAndRespWithData(c, res, err)
}

// detail 字典数据新增
func (ddh dictDataHandler) add(c *gin.Context) {
	var addReq req.CommonSettingDictDataAddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, ddh.srv.Add(c, addReq))
}

// edit 字典数据编辑
func (ddh dictDataHandler) edit(c *gin.Context) {
	var editReq req.CommonSettingDictDataEditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, ddh.srv.Edit(c, editReq))
}

// del 字典数据删除
func (ddh dictDataHandler) del(c *gin.Context) {
	var delReq req.CommonSettingDictDataDelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, ddh.srv.Del(c, delReq))
}
