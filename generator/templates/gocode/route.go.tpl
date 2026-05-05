package {{{ if eq .PackageName "curd" }}} businesses {{{ else }}} {{{ .PackageName }}} {{{ end }}}

import (
    "github.com/gin-gonic/gin"
    schemas "inuang/apps/api/schemas/businesses"
    services "inuang/apps/api/services/businesses"
    "inuang/core"
    "inuang/core/request"
    "inuang/core/response"
    "inuang/util"
)

var {{{ .EntityName }}}Group = core.Group("/", new{{{ .EntityName }}}Handler, reg{{{ .EntityName }}})

func new{{{ .EntityName }}}Handler(srv services.I{{{ .EntityName }}}Service) *{{{ toCamelCase .ModuleName }}}Handler {
	return &{{{ toCamelCase .ModuleName }}}Handler{srv: srv}
}

func reg{{{ .EntityName }}}(rg *gin.RouterGroup, group *core.GroupBase) error {
	return group.Reg(func(handle *{{{ toCamelCase .ModuleName }}}Handler) {
		rg.GET("/{{{ .ModuleName }}}/list", handle.list)
		rg.GET("/{{{ .ModuleName }}}/detail", handle.detail)
		rg.POST("/{{{ .ModuleName }}}/add", handle.add)
		rg.POST("/{{{ .ModuleName }}}/edit", handle.edit)
		rg.POST("/{{{ .ModuleName }}}/del", handle.del)
	})
}

type {{{ toCamelCase .ModuleName }}}Handler struct {
	srv services.I{{{ .EntityName }}}Service
}


// @Summary 获取{{{ .ModuleName }}}列表
// @Description 获取{{{ .ModuleName }}}列表，支持分页和条件查询
// @Tags {{{ .TableComment }}}
// @Accept application/json
// @Produce application/json
// @Security TokenAuth
// @Param PageNo query int false "页码" default(1)
// @Param PageSize query int false "每页条数" default(10)
// @Param listReq query schemas.{{{ .EntityName }}}ListReq false "{{{ .ModuleName }}}查询条件"
// @Success 200 {object} response.Response{data=response.PageResp{lists=[]schemas.{{{ .EntityName }}}Resp}} "获取成功，返回列表数据"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /{{{ .ModuleName }}}/list [get]
func (hd {{{ toCamelCase .ModuleName }}}Handler) list(c *gin.Context) {
	var page request.PageReq
	var listReq schemas.{{{.EntityName }}}ListReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	res, err := hd.srv.List(c, page, listReq)
	response.CheckAndRespWithData(c, res, err)
}

// @Summary 获取{{{ .ModuleName }}}详情
// @Description 根据Code获取{{{ .ModuleName }}}详情信息
// @Tags {{{ .TableComment }}}
// @Accept application/json
// @Produce application/json
// @Security TokenAuth
// @Param code query string true "{{{ .ModuleName }}}Code"
// @Success 200 {object} response.Response{data=schemas.{{{ .EntityName }}}Resp} "获取成功，返回详情数据"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 404 {object} response.Response "数据不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /{{{ .ModuleName }}}/detail [get]
func (hd {{{ toCamelCase .ModuleName }}}Handler) detail(c *gin.Context) {
	var detailReq schemas.{{{ .EntityName }}}DetailReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := hd.srv.Detail(c, detailReq.Code)
	response.CheckAndRespWithData(c, res, err)
}

// @Summary 新增{{{ .ModuleName }}}
// @Description 新增一条{{{ .ModuleName }}}记录
// @Tags {{{ .TableComment }}}
// @Accept application/json
// @Produce application/json
// @Security TokenAuth
// @Param data body schemas.{{{ .EntityName }}}AddReq true "{{{ .ModuleName }}}新增数据"
// @Success 200 {object} response.Response "新增成功"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /{{{ .ModuleName }}}/add [post]
func (hd {{{ toCamelCase .ModuleName }}}Handler) add(c *gin.Context) {
	var addReq schemas.{{{ .EntityName }}}AddReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &addReq)) {
		return
	}
	response.CheckAndResp(c, hd.srv.Add(c, addReq))
}

// @Summary 编辑{{{ .ModuleName }}}
// @Description 根据Code编辑{{{ .ModuleName }}}记录
// @Tags {{{ .TableComment }}}
// @Accept application/json
// @Produce application/json
// @Security TokenAuth
// @Param data body schemas.{{{ .EntityName }}}EditReq true "{{{ .ModuleName }}}编辑数据"
// @Success 200 {object} response.Response "编辑成功"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 404 {object} response.Response "数据不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /{{{ .ModuleName }}}/edit [post]
func (hd {{{ toCamelCase .ModuleName }}}Handler) edit(c *gin.Context) {
	var editReq schemas.{{{ .EntityName }}}EditReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &editReq)) {
		return
	}
	response.CheckAndResp(c, hd.srv.Edit(c, editReq))
}

// @Summary 删除{{{ .ModuleName }}}
// @Description 根据Code删除{{{ .ModuleName }}}记录
// @Tags {{{ .TableComment }}}
// @Accept application/json
// @Produce application/json
// @Security TokenAuth
// @Param data body schemas.{{{ .EntityName }}}DelReq true "{{{ .ModuleName }}}删除数据"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 404 {object} response.Response "数据不存在"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /{{{ .ModuleName }}}/del [post]
func (hd {{{ toCamelCase .ModuleName }}}Handler) del(c *gin.Context) {
	var delReq schemas.{{{ .EntityName }}}DelReq
	if response.IsFailWithResp(c, util.VerifyUtil.VerifyBody(c, &delReq)) {
		return
	}
	response.CheckAndResp(c, hd.srv.Del(c, delReq.Code))
}