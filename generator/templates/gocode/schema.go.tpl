package {{{ if eq .PackageName "curd" }}} schemas {{{ else }}} {{{ .PackageName }}} {{{ end }}}

import (
	"inuang/core"
)

//{{{ .EntityName }}}ListReq {{{ .FunctionName }}}列表参数
type {{{ .EntityName }}}ListReq struct {
    {{{- range .Columns }}}
    {{{- if .IsQuery }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `form:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}

//{{{ .EntityName }}}DetailReq {{{ .FunctionName }}}详情参数
type {{{ .EntityName }}}DetailReq struct {
    {{{- $hasCode := false }}}
    {{{- range .Columns }}}
    {{{- if eq .ColumnName "code" }}}
    {{{- $hasCode = true }}}
    {{{- end }}}
    {{{- end }}}

    {{{- range .Columns }}}
    {{{- if or (and (eq .ColumnName "code") $hasCode) (and (eq .ColumnName "id") (not $hasCode) .IsPk) }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `form:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}

//{{{ .EntityName }}}AddReq {{{ .FunctionName }}}新增参数
type {{{ .EntityName }}}AddReq struct {
    {{{- range .Columns }}}
    {{{- if .IsInsert }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `form:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}

//{{{ .EntityName }}}EditReq {{{ .FunctionName }}}修改参数
type {{{ .EntityName }}}EditReq struct {
    {{{- range .Columns }}}
    {{{- if .IsEdit }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `form:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}

//{{{ .EntityName }}}DelReq {{{ .FunctionName }}}删除参数
type {{{ .EntityName }}}DelReq struct {
    {{{- $hasCode := false }}}
    {{{- range .Columns }}}
    {{{- if eq .ColumnName "code" }}}
    {{{- $hasCode = true }}}
    {{{- end }}}
    {{{- end }}}

    {{{- range .Columns }}}
    {{{- if or (and (eq .ColumnName "code") $hasCode) (and (eq .ColumnName "id") (not $hasCode) .IsPk) }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `form:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}

//{{{ .EntityName }}}Resp {{{ .FunctionName }}}返回信息
type {{{ .EntityName }}}Resp struct {
	{{{- range .Columns }}}
    {{{- if or .IsList .IsPk }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ .JavaType }}} `json:"{{{ toLowerCamelCase .JavaField }}}" structs:"{{{ toLowerCamelCase .JavaField }}}"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}
