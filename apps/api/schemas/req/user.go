package req

import (
	"time"
)

// UserAdminLoginReq 系统登录参数
type UserLoginReq struct {
	Username string `json:"username" binding:"required,min=2,max=20"` // 账号
	Password string `json:"password" binding:"required,min=6,max=32"` // 密码
}

// UserLogoutReq 登录退出参数
type UserLogoutReq struct {
	Token string `header:"token" binding:"required"` // 令牌
}

// UserLoginLogReq 登录日志列表参数
type UserLoginLogReq struct {
	Username  string    `form:"username"`                             // 登录账号
	Status    int       `form:"status" binding:"omitempty,oneof=1 2"` // 执行状态: [1=成功, 2=失败]
	StartTime time.Time `form:"startTime" time_format:"2006-01-02"`   // 开始时间
	EndTime   time.Time `form:"endTime" time_format:"2006-01-02"`     // 结束时间
}
