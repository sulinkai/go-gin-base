package middleware

import (
	"inuang/config"
	"inuang/core/response"
	"inuang/util"
	"strings"

	"github.com/gin-gonic/gin"
)



// TokenAuth Token认证中间件
func TokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 路由转权限
		auths := strings.ReplaceAll(strings.Replace(c.Request.URL.Path, "/api/", "", 1), "/", ":")

		// 免登录接口
		if util.ToolsUtil.Contains(config.UserConfig.NotLoginUri, auths) {
			c.Next()
			return
		}

		// 使用单例模式获取用户信息 (内部自动适配模式、懒加载解析、并实时校验状态)
		claims, err := util.Auth.User(c)
		if err != nil {
			errStr := err.Error()
			// 默认使用 TokenInvalid 状态码，但消息内容透传实时的 errStr
			respCode := response.TokenInvalid
			
			// 如果是确实没传 token，维持使用 TokenEmpty 状态码
			if errStr == "gateway payload missing" || errStr == "session token missing" {
				respCode = response.TokenEmpty
			} else if errStr == "user disabled" {
				respCode = response.LoginDisableError
			}

			response.FailWithMsg(c, respCode, errStr)
			c.Abort()
			return
		}

		uid := claims.Id

		// 免权限验证接口
		if util.ToolsUtil.Contains(config.UserConfig.NotAuthUri, auths) || uid == 1 {
			c.Next()
			return
		}

		//roleId是字符串逗号隔开
		//roleIds := strings.Split(mapping.Role, ",")
		//for _, roleId := range roleIds {
		//	cacheRoleIds := []uint{}
		//	if util.RedisUtil.HExists(config.UserConfig.UserRolesKey, roleId) {
		//		cacheRoleIds = append(cacheRoleIds, util.ToolsUtil.StringToUint(roleId))
		//	}
		//	err := permSrv.CacheRoleMenusByRoleIds(cacheRoleIds)
		//	if err != nil {
		//		core.Logger.Errorf("TokenAuth CacheRoleMenusByRoleId err: err=[%+v]", err)
		//		response.Fail(c, response.SystemError)
		//		c.Abort()
		//		return
		//	}
		//}

		//// 批量获取所有角色的权限
		//rolePermissions := util.RedisUtil.HMGet(config.UserConfig.UserRolesKey, roleIds...)
		//
		//// 使用 map 合并权限并去重
		//permissionMap := make(map[string]bool)
		//for _, permissions := range rolePermissions {
		//	if permissions != "" {
		//		for _, perm := range strings.Split(permissions, ",") {
		//			if perm != "" {
		//				permissionMap[perm] = true
		//			}
		//		}
		//	}
		//}
		//// 转换为切片用于验证
		//var allPermissions []string
		//for perm := range permissionMap {
		//	allPermissions = append(allPermissions, perm)
		//}

		//// 验证是否有权限操作
		//if !(len(allPermissions) > 0 && util.ToolsUtil.Contains(allPermissions, auths)) {
		//	response.Fail(c, response.NoPermission)
		//	c.Abort()
		//	return
		//}

	}
}
