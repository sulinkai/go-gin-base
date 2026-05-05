package businesses

import (
	"github.com/gin-gonic/gin"
	services "inuang/apps/api/services/businesses"
	"inuang/core"
	"inuang/core/response"
)

var CheckCheckpassGroup = core.Group("/", newCheckCheckpassHandler, regCheckCheckpass)

func newCheckCheckpassHandler(srv services.ICheckCheckpassService) *CheckCheckpassHandler {
	return &CheckCheckpassHandler{srv: srv}
}

func regCheckCheckpass(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *CheckCheckpassHandler) {
		rg.GET("/check/checkpass", handle.checkPass)
	})
}

type CheckCheckpassHandler struct {
	srv services.ICheckCheckpassService
}

// @Tags 定时检查管理
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=any} "获取成功，返回详情数据"
// @Router /check/checkpass [get]
func (hd CheckCheckpassHandler) checkPass(c *gin.Context) {
	res, err := hd.srv.CheckPass(c)
	response.CheckOkAndRespWithData(c, res, err)
}
