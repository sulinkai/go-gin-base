package user

import (
	"inuang/apps/api/schemas/req"
	"inuang/apps/api/services/user"
	"inuang/core"
	"inuang/core/response"
	"inuang/util"

	"github.com/gin-gonic/gin"
)

var LoginGroup = core.Group("/user", newLoginHandler, regLogin)

func newLoginHandler(srv user.IUserLoginService) *loginHandler {
	return &loginHandler{srv: srv}
}

func regLogin(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *loginHandler) {
		rg.POST("/login", handle.login)
		rg.POST("/logout", handle.logout)
	})
}

type loginHandler struct {
	srv user.IUserLoginService
}

// @Summary 用户登录
// @Description 用户登录系统，获取访问令牌
// @Tags 系统管理-登录管理
// @Accept application/json
// @Produce application/json
// @Param data body req.UserLoginReq true "登录信息"
// @Success 200 {object} response.Response{data=resp.UserLoginResp} "登录成功，返回用户信息和令牌"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "用户名或密码错误"
// @Router /user/login [post]
func (lh loginHandler) login(c *gin.Context) {
	var loginReq req.UserLoginReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyJSON(c, &loginReq)) {
		return
	}
	res, err := lh.srv.Login(c, &loginReq)
	response.CheckAndRespWithData(c, res, err)
}

// @Summary 用户登出
// @Description 用户退出登录，清除令牌
// @Tags 系统管理-登录管理
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response "登出成功"
// @Router /user/logout [post]
func (lh loginHandler) logout(c *gin.Context) {
	var logoutReq req.UserLogoutReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyHeader(c, &logoutReq)) {
		return
	}
	response.CheckAndResp(c, lh.srv.Logout(c, &logoutReq))
}
