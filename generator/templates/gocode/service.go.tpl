package {{{ if eq .PackageName "curd" }}} businesses {{{ else }}} {{{ .PackageName }}} {{{ end }}}

import (
	"github.com/gin-gonic/gin"
    "gorm.io/gorm"
    models "inuang/apps/api/models/businesses"
    schemas "inuang/apps/api/schemas/businesses"
    "inuang/config"
    "inuang/core/request"
    "inuang/core/response"
    "inuang/util"
    "time"
)

type I{{{.EntityName}}}Service interface {
	List(c *gin.Context,page request.PageReq, listReq schemas.{{{ .EntityName }}}ListReq) (res response.PageResp, e error)
	Detail(c *gin.Context,code string) (res schemas.{{{ .EntityName }}}Resp, e error)
	Add(c *gin.Context,addReq schemas.{{{ .EntityName }}}AddReq) (e error)
	Edit(c *gin.Context,editReq schemas.{{{ .EntityName }}}EditReq) (e error)
	Del(c *gin.Context,code string) (e error)
}

//New{{{ .EntityName }}}Service 初始化
func New{{{ .EntityName }}}Service(db *gorm.DB) I{{{ .EntityName }}}Service {
	return &{{{ .EntityName }}}Service{db: db}
}

//{{{ .EntityName }}}Service {{{ .FunctionName }}}服务实现类
type {{{ .EntityName }}}Service struct {
	db *gorm.DB
}

//List {{{ .FunctionName }}}列表
func (srv {{{ .EntityName }}}Service) List(c *gin.Context,page request.PageReq, listReq schemas.{{{ .EntityName }}}ListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	model := srv.db.Model(&models.{{{ .EntityName }}}{})
	{{{- range .Columns }}}
	{{{- if .IsQuery }}}
	{{{- $queryOpr := index $.ModelOprMap .QueryType }}}
	{{{- if and (eq .JavaType "string") (eq $queryOpr "like") }}}
	if listReq.{{{ title (toCamelCase .ColumnName) }}} != "" {
        model = model.Where("{{{ .ColumnName }}} like ?", "%"+listReq.{{{ title (toCamelCase .ColumnName) }}}+"%")
    }
    {{{- else }}}
    {{{- if or (eq .JavaType "core.OnlyRespTsTime") (eq .JavaType "time.Time") }}}
    if !time.Time(listReq.{{{ title (toCamelCase .ColumnName) }}}).IsZero() {
    {{{- else if eq .JavaType "string" }}}
    if listReq.{{{ title (toCamelCase .ColumnName) }}} != "" {
    {{{- else }}}
    if listReq.{{{ title (toCamelCase .ColumnName) }}} >= 0 {
    {{{- end }}}
        model = model.Where("{{{ .ColumnName }}} = ?", listReq.{{{ title (toCamelCase .ColumnName) }}})
    }
    {{{- end }}}
    {{{- end }}}
    {{{- end }}}
	{{{- if contains .AllFields "is_delete" }}}
	model = model.Where("is_delete = ?", 0)
	{{{- end }}}
	// 总数
	var count int64
	err := model.Count(&count).Error
	if e = response.CheckErr(err, "List Count err"); e != nil {
		return
	}
	// 数据
	var objs []models.{{{ .EntityName }}}
	err = model.Limit(limit).Offset(offset).Order("id desc").Find(&objs).Error
	if e = response.CheckErr(err, "List Find err"); e != nil {
		return
	}
	resps := []schemas.{{{ .EntityName }}}Resp{}
	response.Copy(&resps, objs)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    resps,
	}, nil
}

//Detail {{{ .FunctionName }}}详情
func (srv {{{ .EntityName }}}Service) Detail(c *gin.Context,code string) (res schemas.{{{ .EntityName }}}Resp, e error) {
	var obj models.{{{ .EntityName }}}
	err := srv.db.Where("code = ?{{{ if contains .AllFields "is_delete" }}} AND is_delete = ?{{{ end }}}", code{{{ if contains .AllFields "is_delete" }}}, 0{{{ end }}}).Limit(1).First(&obj).Error
	if e = response.CheckErrDBNotRecord(err, "数据不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Detail First err"); e != nil {
		return
	}
	response.Copy(&res, obj)
	{{{- range .Columns }}}
    {{{- if and .IsEdit (contains (slice "image" "avatar" "logo" "img") .JavaField) }}}
    res.Avatar = util.UrlUtil.ToAbsoluteUrl(res.Avatar)
    {{{- end }}}
    {{{- end }}}
	return
}

//Add {{{ .FunctionName }}}新增
func (srv {{{ .EntityName }}}Service) Add(c *gin.Context,addReq schemas.{{{ .EntityName }}}AddReq) (e error) {
	var obj models.{{{ .EntityName }}}
	response.Copy(&obj, addReq)
	adminCode := config.UserConfig.GetUserCode(c)
    obj.CreateUserCode = adminCode
    obj.UpdateUserCode = adminCode
    obj.Code = util.GetInstance().Generate32BitStringCode()
	err := srv.db.Create(&obj).Error
	e = response.CheckErr(err, "Add Create err")
	return
}

//Edit {{{ .FunctionName }}}编辑
func (srv {{{ .EntityName }}}Service) Edit(c *gin.Context,editReq schemas.{{{ .EntityName }}}EditReq) (e error) {
	var obj models.{{{ .EntityName }}}
	err := srv.db.Where("code = ?{{{ if contains .AllFields "is_delete" }}} AND is_delete = ?{{{ end }}}", editReq.Code{{{ if contains .AllFields "is_delete" }}}, 0{{{ end }}}).Limit(1).First(&obj).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "数据不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Edit First err"); e != nil {
		return
	}
	// 更新
	response.Copy(&obj, editReq)
	obj.UpdateUserCode = config.UserConfig.GetUserCode(c)
	err = srv.db.Model(&obj).Updates(obj).Error
	e = response.CheckErr(err, "Edit Updates err")
	return
}

//Del {{{ .FunctionName }}}删除
func (srv {{{ .EntityName }}}Service) Del(c *gin.Context,code string) (e error) {
	var obj models.{{{ .EntityName }}}
	err := srv.db.Where("code = ?{{{ if contains .AllFields "is_delete" }}} AND is_delete = ?{{{ end }}}", code{{{ if contains .AllFields "is_delete" }}}, 0{{{ end }}}).Limit(1).First(&obj).Error
	// 校验
	if e = response.CheckErrDBNotRecord(err, "数据不存在!"); e != nil {
		return
	}
	if e = response.CheckErr(err, "Del First err"); e != nil {
		return
	}
    // 删除
    {{{- if contains .AllFields "is_delete" }}}
    obj.IsDelete = 1
    obj.DeleteTime = time.Now()
    obj.UpdateUserCode = config.UserConfig.GetUserCode(c)
    err = srv.db.Save(&obj).Error
    e = response.CheckErr(err, "Del Save err")
    {{{- else }}}
    err = srv.db.Delete(&obj).Error
    e = response.CheckErr(err, "Del Delete err")
    {{{- end }}}
	return
}
