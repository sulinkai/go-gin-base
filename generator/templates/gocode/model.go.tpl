package {{{ if eq .PackageName "curd" }}} models {{{ else }}} {{{ .PackageName }}} {{{ end }}}

import "time"

//{{{ .EntityName }}} {{{ .FunctionName }}}实体
type {{{ .EntityName }}} struct {
	{{{- range .Columns }}}
    {{{- if not (contains $.SubTableFields .ColumnName) }}}
    {{{ title (toCamelCase .JavaField) }}} {{{ if eq .JavaType "core.OnlyRespTsTime" }}} time.Time {{{ else }}} {{{ .JavaType }}} {{{ end }}} `gorm:"{{{ if .IsPk }}}primarykey;{{{ end }}}{{{ if eq .ColumnName "create_time" }}}autoCreateTime;not null;{{{ end }}}{{{ if eq .ColumnName "update_time" }}}autoUpdateTime;not null;{{{ end }}}{{{ if eq .ColumnName "delete_time" }}}default:null;{{{ end }}}comment:'{{{ .ColumnComment }}}'"` // {{{ .ColumnComment }}}
    {{{- end }}}
    {{{- end }}}
}
