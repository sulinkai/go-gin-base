package resp

import (
	"inuang/core"
)

// UserLoginResp 系统登录返回信息
type UserLoginResp struct {
	Token string `json:"token"`
}

// UserLoginLogResp 登录日志返回信息
type UserLoginLogResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Username   string              `json:"username" structs:"username"`     // 登录账号
	Ip         string              `json:"ip" structs:"ip"`                 // 来源IP
	Os         string              `json:"os" structs:"os"`                 // 操作系统
	Browser    string              `json:"browser" structs:"browser"`       // 浏览器
	Status     int                 `json:"status" structs:"status"`         // 操作状态: [1=成功, 2=失败]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
}
