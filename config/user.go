package config

import "github.com/gin-gonic/gin"

// UserConfig 公共配置
var UserConfig = userConfig{
	// 管理缓存键
	UserManageKey: "user:manage",
	// 角色缓存键
	UserRolesKey: "user:roles",
	// 令牌缓存键
	UserTokenKey: "user:token:",
	// 令牌的集合
	UserTokenSet: "user:token:set:",

	// 免登录验证
	NotLoginUri: []string{
		"user:login",          // 登录接口
		"common:index:config", // 配置接口
		"check:checkpass",     // 登录接口
	},

	// 免权限验证
	NotAuthUri: []string{
		"user:logout",           // 退出登录
		"user:menu:menus",       // 系统菜单
		"user:menu:route",       // 菜单路由
		"user:apps:upInfo",      // 管理员更新
		"user:apps:self",        // 管理员信息
		"user:role:all",         // 所有角色
		"user:post:all",         // 所有岗位
		"user:dept:list",        // 所有部门
		"setting:dict:type:all", // 所有字典类型
		"setting:dict:data:all", // 所有字典数据
		"article:cate:all",      // 所有文章分类
	},

	// 演示模式白名单
	ShowWhitelistUri: []string{
		"user:login",  // 登录接口
		"user:logout", // 退出登录
	},

	// 请求临时数据
	SuperAdminId:    1,
	SuperAdminCode:  "12f6c677c6c02d927b43526fea282bf7",
	ReqUserCodeKey:  "user_code",
	ReqUserIdKey:    "user_id",
	ReqRoleIdKey:    "role",
	ReqRoleCodesKey: "role_codes",
	ReqUsernameKey:  "username",
	ReqNicknameKey:  "nickname",
}

type userConfig struct {
	UserManageKey    string
	UserRolesKey     string
	UserTokenKey     string
	UserTokenSet     string
	NotLoginUri      []string
	NotAuthUri       []string
	ShowWhitelistUri []string
	SuperAdminId     uint
	SuperAdminCode   string
	ReqUserCodeKey   string
	ReqUserIdKey     string
	ReqRoleIdKey     string
	ReqRoleCodesKey  string
	ReqUsernameKey   string
	ReqNicknameKey   string
}

func (cnf userConfig) GetUserCode(c *gin.Context) string {
	userCode, ok := c.Get(cnf.ReqUserCodeKey)
	if !ok {
		return ""
	}
	return userCode.(string)
}

func (cnf userConfig) GetUserId(c *gin.Context) uint {
	userId, ok := c.Get(cnf.ReqUserIdKey)
	if !ok {
		return 0
	}
	return userId.(uint)
}

func (cnf userConfig) GetRoleId(c *gin.Context) string {
	roleId, ok := c.Get(cnf.ReqRoleIdKey)
	if !ok {
		return ""
	}
	return roleId.(string)
}

func (cnf userConfig) GetRoleCodes(c *gin.Context) []string {
	roleCodes, ok := c.Get(cnf.ReqRoleCodesKey)
	if !ok {
		return []string{}
	}
	return roleCodes.([]string)
}

func (cnf userConfig) GetUsername(c *gin.Context) string {
	username, ok := c.Get(cnf.ReqUsernameKey)
	if !ok {
		return ""
	}
	return username.(string)
}

func (cnf userConfig) GetNickname(c *gin.Context) string {
	nickname, ok := c.Get(cnf.ReqNicknameKey)
	if !ok {
		return ""
	}
	return nickname.(string)
}