package resp

import (
	"inuang/core"
)

// UserAdminResp 管理员返回信息
type UserAdminResp struct {
	ID            uint                `json:"id" structs:"id"`                       // 主键
	Code          string              `json:"code" structs:"code"`                   // code
	UserCode      string              `json:"userCode" structs:"userCode"`           // 用户code
	Username      string              `json:"username" structs:"username"`           // 账号
	Nickname      string              `json:"nickname" structs:"nickname"`           // 昵称
	Mobile        string              `json:"mobile" structs:"mobile"`               // 手机号
	Avatar        string              `json:"avatar" structs:"avatar"`               // 头像
	RoleCodes     string              `json:"roleCodes" structs:"roleCodes"`         // 角色
	DeptCode      string              `json:"deptCode" structs:"deptCode"`           // 部门ID
	PostCode      string              `json:"postCode" structs:"postCode"`           // 岗位ID
	Dept          string              `json:"dept" structs:"dept"`                   // 部门
	Roles         string              `json:"roles" structs:"roles"`                 // 角色
	IsMultipoint  uint8               `json:"isMultipoint" structs:"isMultipoint"`   // 多端登录: [0=否, 1=是]
	IsDisable     uint8               `json:"isDisable" structs:"isDisable"`         // 是否禁用: [0=否, 1=是]
	LastLoginIp   string              `json:"lastLoginIp" structs:"lastLoginIp"`     // 最后登录IP
	LastLoginTime core.OnlyRespTsTime `json:"lastLoginTime" structs:"lastLoginTime"` // 最后登录时间
	CreateTime    core.OnlyRespTsTime `json:"createTime" structs:"createTime"`       // 创建时间
	UpdateTime    core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"`       // 更新时间
}

// UserAdminSelfOneResp 当前管理员返回部分信息
type UserAdminSelfOneResp struct {
	ID            uint                `json:"id" structs:"id"`                       // 主键
	Code          string              `json:"code" structs:"code"`                   // code
	Username      string              `json:"username" structs:"username"`           // 账号
	Nickname      string              `json:"nickname" structs:"nickname"`           // 昵称
	Avatar        string              `json:"avatar" structs:"avatar"`               // 头像
	Roles         string              `json:"roles" structs:"roles"`                 // 角色
	Dept          string              `json:"dept" structs:"dept"`                   // 部门
	IsMultipoint  uint8               `json:"isMultipoint" structs:"isMultipoint"`   // 多端登录: [0=否, 1=是]
	IsDisable     uint8               `json:"isDisable" structs:"isDisable"`         // 是否禁用: [0=否, 1=是]
	LastLoginIp   string              `json:"lastLoginIp" structs:"lastLoginIp"`     // 最后登录IP
	LastLoginTime core.OnlyRespTsTime `json:"lastLoginTime" structs:"lastLoginTime"` // 最后登录时间
	CreateTime    core.OnlyRespTsTime `json:"createTime" structs:"createTime"`       // 创建时间
	UpdateTime    core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"`       // 更新时间
}

// UserAdminSelfResp 当前系统管理员返回信息
type UserAdminSelfResp struct {
	User        UserAdminSelfOneResp `json:"user" structs:"user"`               // 用户信息
	Permissions []string             `json:"permissions" structs:"permissions"` // 权限集合: [[*]=>所有权限, ['article:add']=>部分权限]
}

// UserRoleSimpleResp 系统角色返回简单信息
type UserRoleSimpleResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Code       string              `json:"code" structs:"code"`             // code
	Name       string              `json:"name" structs:"name"`             // 角色名称
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// UserRoleResp 系统角色返回信息
type UserRoleResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Code       string              `json:"code" structs:"code"`             // code
	Name       string              `json:"name" structs:"name"`             // 角色名称
	Remark     string              `json:"remark" structs:"remark"`         // 角色备注
	Menus      []uint              `json:"menus" structs:"menus"`           // 关联菜单
	MenuCodes  []string            `json:"menuCodes" structs:"menuCodes"`   // 关联菜单
	Member     int64               `json:"member" structs:"member"`         // 成员数量
	Sort       uint16              `json:"sort" structs:"sort"`             // 角色排序
	IsDisable  uint8               `json:"isDisable" structs:"isDisable"`   // 是否禁用: [0=否, 1=是]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// UserAdminMenuResp 系统菜单返回信息
type UserAdminMenuResp struct {
	ID         uint                `json:"id" structs:"id"`                       // 主键
	Code       string              `json:"code" structs:"code"`                   // code
	ParentCode string              `json:"parentCode" structs:"parentCode"`       // parentCode
	Pid        uint                `json:"pid" structs:"pid"`                     // 上级菜单
	MenuType   string              `json:"menuType" structs:"menuType"`           // 权限类型: [M=目录, C=菜单, A=按钮]
	MenuName   string              `json:"menuName" structs:"menuName"`           // 菜单名称
	MenuIcon   string              `json:"menuIcon" structs:"menuIcon"`           // 菜单图标
	MenuSort   uint16              `json:"menuSort" structs:"menuSort"`           // 菜单排序
	Perms      string              `json:"perms" structs:"perms"`                 // 权限标识
	Paths      string              `json:"paths" structs:"paths"`                 // 路由地址
	Component  string              `json:"component" structs:"component"`         // 前端组件
	Selected   string              `json:"selected" structs:"selected"`           // 选中路径
	Params     string              `json:"params" structs:"params"`               // 路由参数
	IsCache    uint8               `json:"isCache" structs:"isCache"`             // 是否缓存: [0=否, 1=是]
	IsShow     uint8               `json:"isShow" structs:"isShow"`               // 是否显示: [0=否, 1=是]
	IsDisable  uint8               `json:"isDisable" structs:"isDisable"`         // 是否禁用: [0=否, 1=是]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"`       // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"`       // 更新时间
	Children   []UserAdminMenuResp `json:"children,omitempty" structs:"children"` // 子集
}

// UserAdminDeptResp 系统部门返回信息
type UserAdminDeptResp struct {
	ID         uint                `json:"id" structs:"id"`                       // 主键
	Code       string              `json:"code" structs:"code"`                   // code
	ParentCode string              `json:"parentCode" structs:"parentCode"`       // parentCode
	Name       string              `json:"name" structs:"name"`                   // 部门名称
	Duty       string              `json:"duty" structs:"duty"`                   // 负责人
	Mobile     string              `json:"mobile" structs:"mobile"`               // 联系电话
	Sort       uint16              `json:"sort" structs:"sort"`                   // 排序编号
	IsStop     uint8               `json:"isStop" structs:"isStop"`               // 是否停用: [0=否, 1=是]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"`       // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"`       // 更新时间
	Children   []UserAdminDeptResp `json:"children,omitempty" structs:"children"` // 子集
}

// UserAdminPostResp 系统岗位返回信息
type UserAdminPostResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Code       string              `json:"code" structs:"code"`             // code
	Key        string              `json:"key" structs:"key"`               // 岗位编号
	Name       string              `json:"name" structs:"name"`             // 岗位名称
	Remarks    string              `json:"remarks" structs:"remarks"`       // 岗位备注
	Sort       uint16              `json:"sort" structs:"sort"`             // 岗位排序
	IsStop     uint8               `json:"isStop" structs:"isStop"`         // 是否停用: [0=否, 1=是]
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
	UpdateTime core.OnlyRespTsTime `json:"updateTime" structs:"updateTime"` // 更新时间
}

// UserAdminLogOperateResp 操作日志返回信息
type UserAdminLogOperateResp struct {
	ID         uint                `json:"id" structs:"id"`                 // 主键
	Code       string              `json:"code" structs:"code"`             // code
	Username   string              `json:"username" structs:"username"`     // 用户账号
	Nickname   string              `json:"nickname" structs:"nickname"`     // 用户昵称
	Type       string              `json:"type" structs:"type"`             // 请求类型: GET/POST/PUT
	Title      string              `json:"title" structs:"title"`           // 操作标题
	Method     string              `json:"method" structs:"method"`         // 请求方式
	Ip         string              `json:"ip" structs:"ip"`                 // 请求IP
	Url        string              `json:"url" structs:"url"`               // 请求地址
	Args       string              `json:"args" structs:"args"`             // 请求参数
	Error      string              `json:"error" structs:"error"`           // 错误信息
	Status     int                 `json:"status" structs:"status"`         // 执行状态: [1=成功, 2=失败]
	TaskTime   string              `json:"taskTime" structs:"taskTime"`     // 执行耗时
	StartTime  core.OnlyRespTsTime `json:"startTime" structs:"startTime"`   // 开始时间
	EndTime    core.OnlyRespTsTime `json:"endTime" structs:"endTime"`       // 结束时间
	CreateTime core.OnlyRespTsTime `json:"createTime" structs:"createTime"` // 创建时间
}
