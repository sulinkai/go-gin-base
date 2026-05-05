package user

import "time"

// User 系统用户实体
type User struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Username       string    `gorm:"not null;default:'';comment:'用户账号''"`
	Nickname       string    `gorm:"not null;default:'';comment:'用户昵称'"`
	Password       string    `gorm:"not null;default:'';comment:'用户密码'"`
	Mobile         string    `gorm:"not null;default:'';comment:'手机号'"`
	Avatar         string    `gorm:"not null;default:'';comment:'用户头像'"`
	Salt           string    `gorm:"not null;default:'';comment:'加密盐巴'"`
	Sort           uint16    `gorm:"not null;default:0;comment:'排序编号'"`
	IsMultipoint   uint8     `gorm:"not null;default:0;comment:'多端登录: 0=否, 1=是''"`
	IsDisable      uint8     `gorm:"not null;default:0;comment:'是否禁用: 0=否, 1=是'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`  // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"` // 备注
	LastLoginIp    string    `gorm:"not null;default:'';comment:'最后登录IP'"`
	LastLoginTime  time.Time `gorm:"default:null;comment:'最后登录时间'"`
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// UserAdmin 用户附属-后台管理员实体
type UserAdmin struct {
	Id             uint      `gorm:"primarykey;comment:'主键'"`                // 主键
	Code           string    `gorm:"comment:'编号'"`                           // 编号
	UserCode       string    `gorm:"comment:'用户表 code'"`                     // 用户表 code
	DeptCode       string    `gorm:"comment:'部门表 code'"`                     // 部门表 code
	PostCode       string    `gorm:"comment:'岗位表 code'"`                     // 岗位表 code
	Remark         string    `gorm:"comment:'备注'"`                           // 备注
	IsDelete       uint8     `gorm:"comment:'是否删除: 0=否, 1=是'"`               // 是否删除: 0=否, 1=是
	CreateUserId   string    `gorm:"comment:'创建人'"`                          // 创建人
	CreateUserCode string    `gorm:"comment:'创建人'"`                          // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"` // 创建时间
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"` // 更新时间
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`            // 删除时间
	Status         int8      `gorm:"comment:'状态'"`                           // 状态
	UpdateUserCode string    `gorm:"comment:'更新人'"`                          // 更新人
}

// UserAdminMenu 系统菜单实体
type UserAdminMenu struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	ParentCode     string    `gorm:"not null;default:'';comment:'上级主键code'"`
	MenuType       string    `gorm:"not null;default:'';comment:'权限类型: M=目录，C=菜单，A=按钮''"`
	MenuName       string    `gorm:"not null;default:'';comment:'菜单名称'"`
	MenuIcon       string    `gorm:"not null;default:'';comment:'菜单图标'"`
	MenuSort       uint16    `gorm:"not null;default:0;comment:'菜单排序'"`
	Perms          string    `gorm:"not null;default:'';comment:'权限标识'"`
	Paths          string    `gorm:"not null;default:'';comment:'路由地址'"`
	Component      string    `gorm:"not null;default:'';comment:'前端组件'"`
	Selected       string    `gorm:"not null;default:'';comment:'选中路径'"`
	Params         string    `gorm:"not null;default:'';comment:'路由参数'"`
	IsCache        uint8     `gorm:"not null;default:0;comment:'是否缓存: 0=否, 1=是''"`
	IsShow         uint8     `gorm:"not null;default:1;comment:'是否显示: 0=否, 1=是'"`
	IsDisable      uint8     `gorm:"not null;default:0;comment:'是否禁用: 0=否, 1=是'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// UserAdminPerm 系统角色菜单实体
type UserAdminPerm struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"comment:'编号'"`                           // 编号
	RoleCode       string    `gorm:"comment:'角色表 code'"`                     // 角色表 code
	MenuCode       string    `gorm:"comment:'菜单ID code'"`                    // 菜单ID code
	IsDelete       uint8     `gorm:"comment:'是否删除: 0=否, 1=是'"`               // 是否删除: 0=否, 1=是
	Status         int8      `gorm:"comment:'状态'"`                           // 状态
	Remark         string    `gorm:"comment:'备注'"`                           // 备注
	CreateUserCode string    `gorm:"comment:'创建人'"`                          // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"` // 创建时间
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"` // 更新时间
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`            // 删除时间
	UpdateUserCode string    `gorm:"comment:'更新人'"`                          // 更新人
}

// UserRole 系统角色实体
type UserRole struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	Name           string    `gorm:"not null;default:'';comment:'角色名称''"`
	IsDisable      uint8     `gorm:"not null;default:0;comment:'是否禁用: 0=否, 1=是'"`
	Sort           uint16    `gorm:"not null;default:0;comment:'角色排序'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

type UserRoleUser struct {
	Id             uint      `gorm:"primarykey;comment:'主键'"`                // 主键
	Code           string    `gorm:"comment:'编号'"`                           // 编号
	RoleCode       string    `gorm:"comment:'角色表 code'"`                     // 角色表 code
	UserCode       string    `gorm:"comment:'用户表 code'"`                     // 用户表 code
	IsDelete       uint8     `gorm:"comment:'是否删除: 0=否, 1=是'"`               // 是否删除: 0=否, 1=是
	Status         int8      `gorm:"comment:'状态'"`                           // 状态
	Remark         string    `gorm:"comment:'备注'"`                           // 备注
	CreateUserCode string    `gorm:"comment:'创建人'"`                          // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"` // 创建时间
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"` // 更新时间
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`            // 删除时间
	UpdateUserCode string    `gorm:"comment:'更新人'"`                          // 更新人
}

// UserAdminDept 系统部门实体
type UserAdminDept struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	ParentCode     string    `gorm:"not null;default:'';comment:'上级主键code'"`
	Name           string    `gorm:"not null;default:'';comment:'部门名称''"`
	Duty           string    `gorm:"not null;default:'';comment:'负责人名'"`
	Mobile         string    `gorm:"not null;default:'';comment:'联系电话'"`
	Sort           uint16    `gorm:"not null;default:0;comment:'排序编号'"`
	IsStop         uint8     `gorm:"not null;default:0;comment:'是否停用: 0=否, 1=是'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// UserAdminPost 系统岗位管理
type UserAdminPost struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'岗位编码''"`
	Key            string    `gorm:"comment:'岗位编码'"` // 岗位编码
	Name           string    `gorm:"not null;default:'';comment:'岗位名称''"`
	Remarks        string    `gorm:"not null;default:'';comment:'岗位备注''"`
	Sort           uint16    `gorm:"not null;default:0;comment:'岗位排序'"`
	IsStop         uint8     `gorm:"not null;default:0;comment:'是否停用: 0=否, 1=是'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         int       `gorm:"not null;default:1;comment:'状态'"`   // 状态
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// UserLoginLog 系统登录日志实体
type UserLoginLog struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	UserCode       string    `gorm:"comment:'用户表 code'"`               // 用户表 code
	Username       string    `gorm:"not null;default:'';comment:'登录账号'"`
	Ip             string    `gorm:"not null;default:'';comment:'登录地址'"`
	Os             string    `gorm:"not null;default:'';comment:'操作系统'"`
	Browser        string    `gorm:"not null;default:'';comment:'浏览器'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         uint8     `gorm:"not null;default:0;comment:'操作状态: 1=成功, 0=失败'"`
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}

// UserAdminLog 系统操作日志实体
type UserLog struct {
	ID             uint      `gorm:"primarykey;comment:'主键'"`
	Code           string    `gorm:"not null;default:'';comment:'编号'"` // 编号
	UserCode       string    `gorm:"comment:'用户表 code'"`               // 用户表 code
	Type           string    `gorm:"not null;default:'';comment:'请求类型: GET/POST/PUT'"`
	Title          string    `gorm:"default:'';comment:'操作标题'"`
	Ip             string    `gorm:"not null;default:'';comment:'请求IP'"`
	Url            string    `gorm:"not null;default:'';comment:'请求接口'"`
	Method         string    `gorm:"not null;default:'';comment:'请求方法'"`
	Args           string    `gorm:"comment:'请求参数'"`
	Error          string    `gorm:"comment:'错误信息'"`
	StartTime      time.Time `gorm:"default:null;comment:'开始时间'"`
	EndTime        time.Time `gorm:"default:null;comment:'结束时间'"`
	TaskTime       int64     `gorm:"not null;default:0;comment:'执行耗时'"`
	IsDelete       uint8     `gorm:"not null;default:0;comment:'是否删除: 0=否, 1=是'"`
	Status         uint8     `gorm:"not null;default:0;comment:'执行状态: 1=成功, 2=失败'"`
	Remark         string    `gorm:"not null;default:'';comment:'备注'"`  // 备注
	CreateUserCode string    `gorm:"not null;default:'';comment:'创建人'"` // 创建人
	CreateTime     time.Time `gorm:"autoCreateTime;not null;comment:'创建时间'"`
	UpdateTime     time.Time `gorm:"autoUpdateTime;not null;comment:'更新时间'"`
	UpdateUserCode string    `gorm:"not null;default:'';comment:'更新人'"` // 更新人
	DeleteTime     time.Time `gorm:"default:null;comment:'删除时间'"`       // 删除时间
}
