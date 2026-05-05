package user

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/core"
	"inuang/core/request"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var UserLogGroup = core.Group("/user", newUserLogHandler, regUserLog)

func newUserLogHandler(srv user.IUserLogsServer) *userLogHandler {
	return &userLogHandler{srv: srv}
}

func regUserLog(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *userLogHandler) {
		rg.GET("/admin/log/operate", handle.operate)
		rg.GET("/log/login", handle.loginLog)
	})
}

type userLogHandler struct {
	srv user.IUserLogsServer
}

// operate 操作日志
func (lh userLogHandler) operate(c *gin.Context) {
	var page request.PageReq
	var logReq req.UserLogOperateReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &logReq)) {
		return
	}
	res, err := lh.srv.Operate(c, page, logReq)
	response.CheckAndRespWithData(c, res, err)
}

// loginLog 登录日志
func (lh userLogHandler) loginLog(c *gin.Context) {
	var page request.PageReq
	var logReq req.UserLoginLogReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &logReq)) {
		return
	}
	res, err := lh.srv.LoginLog(c, page, logReq)
	response.CheckAndRespWithData(c, res, err)
}
