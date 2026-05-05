package util

import (
	"bytes"
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var StringUtil = stringUtil{}

// arrayUtil 数组工具类
type stringUtil struct{}

func (su stringUtil) ToSnakeCase(s string) string {
	buf := bytes.Buffer{}
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				buf.WriteRune('_')
			}
			buf.WriteRune(unicode.ToLower(r))
		} else {
			buf.WriteRune(r)
		}
	}
	return buf.String()
}
func (su stringUtil) ToCamelCase(s string) string {
	// 处理空字符串
	if s == "" {
		return ""
	}

	// 分割并过滤空字符串
	words := strings.Split(s, "_")
	filtered := make([]string, 0, len(words))
	for _, word := range words {
		if word != "" {
			filtered = append(filtered, word)
		}
	}

	// 如果没有有效单词，返回空字符串
	if len(filtered) == 0 {
		return ""
	}

	// 转换后续单词首字母大写
	titleCase := cases.Title(language.English)
	for i := 0; i < len(filtered); i++ {
		filtered[i] = titleCase.String(filtered[i])
	}

	return strings.Join(filtered, "")
}

func (su stringUtil) ToLowerCamelCase(s string) string {
	// 处理空字符串
	if s == "" {
		return ""
	}

	// 分割并过滤空字符串
	words := strings.Split(s, "_")
	filtered := make([]string, 0, len(words))
	for _, word := range words {
		if word != "" {
			filtered = append(filtered, word)
		}
	}

	// 如果没有有效单词，返回空字符串
	if len(filtered) == 0 {
		return ""
	}

	// 转换后续单词首字母小写
	filtered[0] = strings.ToLower(filtered[0])
	titleCase := cases.Title(language.English)
	for i := 1; i < len(filtered); i++ {
		filtered[i] = titleCase.String(filtered[i])
	}

	return strings.Join(filtered, "")
}
