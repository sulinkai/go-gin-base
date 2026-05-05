package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var ProtocolGroup = core.Group("/common", newProtocolHandler, regProtocol)

func newProtocolHandler(srv common.ISettingProtocolService) *protocolHandler {
	return &protocolHandler{srv: srv}
}

func regProtocol(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *protocolHandler) {
		rg.GET("/setting/protocol/detail", handle.detail)
		rg.POST("/setting/protocol/save", handle.save)
	})
}

type protocolHandler struct {
	srv common.ISettingProtocolService
}

// detail 获取政策信息
func (ph protocolHandler) detail(c *gin.Context) {
	res, err := ph.srv.Detail(c)
	response.CheckAndRespWithData(c, res, err)
}

// save 保存政策信息
func (ph protocolHandler) save(c *gin.Context) {
	var pReq req.CommonSettingProtocolReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &pReq)) {
		return
	}
	response.CheckAndResp(c, ph.srv.Save(c, pReq))
}
