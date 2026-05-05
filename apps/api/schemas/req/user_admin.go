package req

import (
	"time"
)

// UserAdminListReq 管理员列表参数
type UserAdminListReq struct {
	Username string `form:"username"` // 账号
	Nickname string `form:"nickname"` // 昵称
	//Role     int    `form:"role,default=-1"` // 角色ID
	RoleCode string `form:"roleCode"` // 角色的code
	Mobile   string `form:"mobile"`   // 手机号
}

// UserAdminDetailReq 管理员详情参数
type UserAdminDetailReq struct {
	//ID   uint   `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

type UserBaseReq struct {
	Code         string `form:"code"`                                     // code
	DeptCode     string `form:"deptCode" binding:"required,gt=0"`         // 部门Code
	PostCode     string `form:"postCode" binding:"required,gt=0"`         // 岗位Code
	Username     string `form:"username" binding:"required,min=2,max=20"` // 账号
	Nickname     string `form:"nickname" binding:"required,min=2,max=30"` // 昵称
	Password     string `form:"password"`                                 // 密码
	Mobile       string `form:"mobile" binding:"omitempty"`               // 手机号
	Avatar       string `form:"avatar"`                                   // 头像
	Sort         int    `form:"sort" binding:"gte=0"`                     // 排序
	IsDisable    uint8  `form:"isDisable" binding:"oneof=0 1"`            // 是否禁用: [0=否, 1=是]
	IsMultipoint uint8  `form:"isMultipoint" binding:"oneof=0 1"`         // 多端登录: [0=否, 1=是]
}

// UserAdminAddReq 管理员新增参数
type UserAdminAddReq struct {
	UserBaseReq
	RoleCodes string `form:"roleCodes" binding:""` // 角色
}

// UserAdminEditReq 管理员编辑参数
type UserAdminEditReq struct {
	UserBaseReq
	//ID    uint   `form:"id" binding:"required,gt=0"` // 主键
	Code      string `form:"required"`             // code
	RoleCodes string `form:"roleCodes" binding:""` // 角色
}

// UserUpdateReq 更新基础参数
type UserUpdateReq struct {
	Nickname     string `form:"nickname" binding:"required,min=2,max=30"`     // 昵称
	Avatar       string `form:"avatar"`                                       // 头像
	Password     string `form:"password" binding:"required"`                  // 密码
	CurrPassword string `form:"currPassword" binding:"required,min=6,max=32"` // 密码
}

// UserAdminUpdateReq 管理员更新参数
type UserAdminUpdateReq struct {
	UserUpdateReq
}

// UserAdminDelReq 管理员删除参数
type UserAdminDelReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminDisableReq 管理员状态切换参数
type UserAdminDisableReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserRoleDetailReq 角色详情参数
type UserRoleDetailReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserRoleAddReq 新增角色参数
type UserRoleAddReq struct {
	Name      string `form:"name" binding:"required,min=1,max=30"` // 角色名称
	Sort      int    `form:"sort" binding:"gte=0"`                 // 角色排序
	IsDisable uint8  `form:"isDisable" binding:"oneof=0 1"`        // 是否禁用: [0=否, 1=是]
	Remark    string `form:"remark" binding:"max=200"`             // 角色备注
	MenuIds   string `form:"menuIds"`                              // 关联菜单
	MenuCodes string `form:"menuCodes"`                            // 关联菜单codes
}

// UserRoleEditReq 编辑角色参数
type UserRoleEditReq struct {
	ID        uint   `form:"id" binding:"required,gt=0"`           // 主键
	Code      string `form:"code" binding:"required"`              // 主键
	Name      string `form:"name" binding:"required,min=1,max=30"` // 角色名称
	Sort      int    `form:"sort" binding:"gte=0"`                 // 角色排序
	IsDisable uint8  `form:"isDisable" binding:"oneof=0 1"`        // 是否禁用: [0=否, 1=是]
	Remark    string `form:"remark" binding:"max=200"`             // 角色备注
	//MenuIds   string `form:"menuIds"`                              // 关联菜单
	MenuCodes string `form:"menuCodes"` // 关联菜单codes
}

// UserRoleDelReq 删除角色参数
type UserRoleDelReq struct {
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminMenuDetailReq 菜单详情参数
type UserAdminMenuDetailReq struct {
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminMenuAddReq 新增菜单参数
type UserAdminMenuAddReq struct {
	//Pid        uint   `form:"pid" binding:"gte=0"`                      // 上级菜单
	ParentCode string `form:"parentCode" binding:"omitempty"`           // 上级菜单code
	MenuType   string `form:"menuType" binding:"oneof=M C A"`           // 权限类型: [M=目录, C=菜单, A=按钮]
	MenuName   string `form:"menuName" binding:"required,min=1,max=30"` // 菜单名称
	MenuIcon   string `form:"menuIcon" binding:"max=100"`               // 菜单图标
	MenuSort   int    `form:"menuSort" binding:"gte=0"`                 // 菜单排序
	Perms      string `form:"perms" binding:"max=100"`                  // 权限标识
	Paths      string `form:"paths" binding:"max=200"`                  // 路由地址
	Component  string `form:"component" binding:"max=200"`              // 前端组件
	Selected   string `form:"selected" binding:"max=200"`               // 选中路径
	Params     string `form:"params" binding:"max=200"`                 // 路由参数
	IsCache    uint8  `form:"isCache" binding:"oneof=0 1"`              // 是否缓存: [0=否, 1=是]
	IsShow     uint8  `form:"isShow" binding:"oneof=0 1"`               // 是否显示: [0=否, 1=是]
	IsDisable  uint8  `form:"isDisable" binding:"oneof=0 1"`            // 是否禁用: [0=否, 1=是]
}

// UserAdminMenuEditReq 编辑菜单参数
type UserAdminMenuEditReq struct {
	Code       string `form:"code" binding:"required"`                  // 主键
	ParentCode string `form:"parentCode" binding:"omitempty"`           // 上级菜单code
	MenuType   string `form:"menuType" binding:"oneof=M C A"`           // 权限类型: [M=目录, C=菜单, A=按钮]
	MenuName   string `form:"menuName" binding:"required,min=1,max=30"` // 菜单名称
	MenuIcon   string `form:"menuIcon" binding:"max=100"`               // 菜单图标
	MenuSort   int    `form:"menuSort" binding:"gte=0"`                 // 菜单排序
	Perms      string `form:"perms" binding:"max=100"`                  // 权限标识
	Paths      string `form:"paths" binding:"max=200"`                  // 路由地址
	Component  string `form:"component" binding:"max=200"`              // 前端组件
	Selected   string `form:"selected" binding:"max=200"`               // 选中路径
	Params     string `form:"params" binding:"max=200"`                 // 路由参数
	IsCache    uint8  `form:"isCache" binding:"oneof=0 1"`              // 是否缓存: [0=否, 1=是]
	IsShow     uint8  `form:"isShow" binding:"oneof=0 1"`               // 是否显示: [0=否, 1=是]
	IsDisable  uint8  `form:"isDisable" binding:"oneof=0 1"`            // 是否禁用: [0=否, 1=是]
}

// UserAdminMenuDelReq 删除菜单参数
type UserAdminMenuDelReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminDeptListReq 部门列表参数
type UserAdminDeptListReq struct {
	Name   string `form:"name"`                                     // 部门名称
	IsStop int8   `form:"isStop,default=-1" binding:"oneof=-1 0 1"` // 是否停用: [0=否, 1=是]
}

// UserAdminDeptDetailReq 部门详情参数
type UserAdminDeptDetailReq struct {
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminDeptAddReq 部门新增参数
type UserAdminDeptAddReq struct {
	ParentCode string `form:"parent_code" binding:"omitempty"`       // 部门code
	Name       string `form:"name" binding:"required,min=1,max=100"` // 部门名称
	Duty       string `form:"duty" binding:"omitempty,min=1,max=30"` // 负责人
	Mobile     string `form:"mobile" binding:"omitempty,len=11"`     // 联系电话
	IsStop     uint8  `form:"isStop" binding:"oneof=0 1"`            // 是否停用: [0=否, 1=是]
	Sort       int    `form:"sort" binding:"gte=0,lte=9999"`         // 排序编号
}

// UserAdminDeptEditReq 部门编辑参数
type UserAdminDeptEditReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
	//Pid    uint   `form:"pid" binding:"gte=0"`                   // 部门父级
	ParentCode string `form:"parent_code" binding:"omitempty"`       // 部门code
	Name       string `form:"name" binding:"required,min=1,max=100"` // 部门名称
	Duty       string `form:"duty" binding:"omitempty,min=1,max=30"` // 负责人
	Mobile     string `form:"mobile" binding:"omitempty,len=11"`     // 联系电话
	IsStop     uint8  `form:"isStop" binding:"oneof=0 1"`            // 是否停用: [0=否, 1=是]
	Sort       int    `form:"sort" binding:"gte=0,lte=9999"`         // 排序编号
}

// UserAdminDeptDelReq 部门删除参数
type UserAdminDeptDelReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminPostListReq 岗位列表参数
type UserAdminPostListReq struct {
	Key    string `form:"key"`                                      // 岗位编码
	Name   string `form:"name"`                                     // 岗位名称
	IsStop int8   `form:"isStop,default=-1" binding:"oneof=-1 0 1"` // 是否停用: [0=否, 1=是]
}

// UserAdminPostDetailReq 岗位详情参数
type UserAdminPostDetailReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserAdminPostAddReq 岗位新增参数
type UserAdminPostAddReq struct {
	Key     string `form:"key" binding:"omitempty,min=1,max=30"` // 岗位编码
	Name    string `form:"name" binding:"required,min=1,max=30"` // 岗位名称
	Remarks string `form:"remarks" binding:"max=250"`            // 岗位备注
	IsStop  uint8  `form:"isStop" binding:"oneof=0 1"`           // 是否停用: [0=否, 1=是]
	Sort    int    `form:"sort" binding:"gte=0"`                 // 排序编号
}

// UserAdminPostEditReq 岗位编辑参数
type UserAdminPostEditReq struct {
	Code    string `form:"code" binding:"required"`              // 主键
	Key     string `form:"key" binding:"omitempty,min=1,max=30"` // 岗位编码
	Name    string `form:"name" binding:"required,min=1,max=30"` // 岗位名称
	Remarks string `form:"remarks" binding:"max=250"`            // 岗位备注
	IsStop  uint8  `form:"isStop" binding:"oneof=0 1"`           // 是否停用: [0=否, 1=是]
	Sort    int    `form:"sort" binding:"gte=0"`                 // 排序编号
}

// UserAdminPostDelReq 岗位删除参数
type UserAdminPostDelReq struct {
	//ID uint `form:"id" binding:"required,gt=0"` // 主键
	Code string `form:"code" binding:"required"` // 主键
}

// UserLogOperateReq 操作日志列表参数
type UserLogOperateReq struct {
	Title     string    `form:"title"`                                       // 操作标题
	Username  string    `form:"username"`                                    // 用户账号
	Ip        string    `form:"ip"`                                          // 请求IP
	Type      string    `form:"type" binding:"omitempty,oneof=GET POST PUT"` // 请求类型: GET/POST/PUT
	Status    int       `form:"status" binding:"omitempty,oneof=1 2"`        // 执行状态: [1=成功, 2=失败]
	Url       string    `form:"url"`                                         // 请求地址
	StartTime time.Time `form:"startTime" time_format:"2006-01-02"`          // 开始时间
	EndTime   time.Time `form:"endTime" time_format:"2006-01-02"`            // 结束时间
}
