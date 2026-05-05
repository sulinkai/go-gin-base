package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var CopyrightGroup = core.Group("/common", newCopyrightHandler, regCopyright)

func newCopyrightHandler(srv common.ISettingCopyrightService) *copyrightHandler {
	return &copyrightHandler{srv: srv}
}

func regCopyright(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *copyrightHandler) {
		rg.GET("/setting/copyright/detail", handle.detail)
		rg.POST("/setting/copyright/save", handle.save)
	})
}

type copyrightHandler struct {
	srv common.ISettingCopyrightService
}

// detail 获取备案信息
func (ch copyrightHandler) detail(c *gin.Context) {
	res, err := ch.srv.Detail(c)
	response.CheckAndRespWithData(c, res, err)
}

// save 保存备案信息
func (ch copyrightHandler) save(c *gin.Context) {
	var cReqs []req.CommonSettingCopyrightItemReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSONArray(c, &cReqs)) {
		return
	}
	response.CheckAndResp(c, ch.srv.Save(c, cReqs))
}
