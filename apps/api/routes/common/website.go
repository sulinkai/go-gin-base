package common

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/common"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var WebsiteGroup = core.Group("/common", newWebsiteHandler, regWebsite)

func newWebsiteHandler(srv common.ISettingWebsiteService) *websiteHandler {
	return &websiteHandler{srv: srv}
}

func regWebsite(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *websiteHandler) {
		rg.GET("/setting/website/detail", handle.detail)
		rg.POST("/setting/website/save", handle.save)
	})
}

type websiteHandler struct {
	srv common.ISettingWebsiteService
}

// detail 获取网站信息
func (wh websiteHandler) detail(c *gin.Context) {
	res, err := wh.srv.Detail(c)
	response.CheckAndRespWithData(c, res, err)
}

// save 保存网站信息
func (wh websiteHandler) save(c *gin.Context) {
	var wsReq req.CommonSettingWebsiteReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &wsReq)) {
		return
	}
	response.CheckAndResp(c, wh.srv.Save(c, wsReq))
}
