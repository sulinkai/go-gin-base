package util

import (
	"errors"
	"inuang/apps/api/models/user"
	"inuang/config"
	"inuang/core"
	"strconv"

	"github.com/gin-gonic/gin"
)

type authUtil struct{}

// Auth 鉴权单例
var Auth = &authUtil{}

const ClaimsKey = "claims"

// User 获取当前登录用户信息 (单例懒加载模式)
// 支持多次调用，同一次请求只会解析一次。
func (a *authUtil) User(c *gin.Context) (*CustomClaims, error) {
	// 1. 尝试从上下文读取缓存，避免重复解析
	if claims, ok := a.GetClaims(c); ok {
		return claims, nil
	}

	// 2. 身份提取逻辑 (自动适配模式)
	var claims *CustomClaims
	var err error

	if config.Config.UseApisix {
		claims, err = a.resolveFromApisix(c)
	} else {
		claims, err = a.resolveLocal(c)
	}

	if err != nil {
		return nil, err
	}

	// 3. 【核心逻辑统一】会话与状态实时强校验
	// 获取请求头中的原始 token (用于 Redis 会话一致性检查)
	token := c.Request.Header.Get("token")
	if token == "" {
		return nil, errors.New("session token missing")
	}

	// A. 校验 Redis 会话是否存在 (支持踢人下线、会话过期)
	cacheTokenKey := config.UserConfig.UserTokenKey + token
	if RedisUtil.Exists(cacheTokenKey) <= 0 {
		return nil, errors.New("token invalid")
	}

	// B. 校验用户最新状态 (是否被停用、已删除)
	if _, err := a.checkUserStatusRealTime(claims.Id); err != nil {
		// 如果状态校验不通过（如用户刚被禁用），立刻清理该 Token 所有的 Redis 会话以免其继续访问
		RedisUtil.Del(cacheTokenKey)
		return nil, err
	}

	// C. 令牌自动续签逻辑 (剩余少于30分钟则自动延长)
	if RedisUtil.TTL(cacheTokenKey) < 1800 {
		RedisUtil.Expire(cacheTokenKey, 7200)
	}

	// 4. 解析并验证成功，存入上下文并返回
	a.SetClaims(c, claims)
	return claims, nil
}

// resolveFromApisix 网关从透传 Header 提取 User Payload
func (a *authUtil) resolveFromApisix(c *gin.Context) (*CustomClaims, error) {
	userIdStr := c.Request.Header.Get("X-User-id")
	if userIdStr == "" {
		return nil, errors.New("gateway payload missing")
	}
	id, _ := strconv.ParseUint(userIdStr, 10, 64)
	isMultipoint, _ := strconv.ParseUint(c.Request.Header.Get("X-User-is_multipoint"), 10, 8)
	isDisable, _ := strconv.ParseUint(c.Request.Header.Get("X-User-is_disable"), 10, 8)
	isDelete, _ := strconv.ParseUint(c.Request.Header.Get("X-User-is_delete"), 10, 8)

	claims := &CustomClaims{
		Id:           uint(id),
		Code:         c.Request.Header.Get("X-User-code"),
		Username:     c.Request.Header.Get("X-User-username"),
		Nickname:     c.Request.Header.Get("X-User-nickname"),
		Mobile:       c.Request.Header.Get("X-User-mobile"),
		Avatar:       c.Request.Header.Get("X-User-avatar"),
		IsMultipoint: uint8(isMultipoint),
		IsDisable:    uint8(isDisable),
		IsDelete:     uint8(isDelete),
		Key:          c.Request.Header.Get("X-User-key"),
	}

	return claims, nil
}

// resolveLocal 本地从原始 JWT Token 提取数据
func (a *authUtil) resolveLocal(c *gin.Context) (*CustomClaims, error) {
	token := c.Request.Header.Get("token")
	if token == "" {
		return nil, errors.New("token empty")
	}

	// 仅校验 JWT 签名与基础格式，不进行业务逻辑判定
	return JwtUtil.ParseToken(token)
}

// checkUserStatusRealTime 统一的状态一致性校验逻辑
func (a *authUtil) checkUserStatusRealTime(uid uint) (*user.User, error) {
	uidStr := strconv.FormatUint(uint64(uid), 10)
	var mapping user.User

	cacheData := RedisUtil.HGet(config.UserConfig.UserManageKey, uidStr)
	if cacheData == "" {
		err := core.GetDB().Where("id = ? AND is_delete = ?", uid, 0).Limit(1).First(&mapping).Error
		if err != nil {
			return nil, errors.New("user not found")
		}
		str, _ := ToolsUtil.ObjToJson(&mapping)
		RedisUtil.HSet(config.UserConfig.UserManageKey, uidStr, str, 0)
	} else {
		ToolsUtil.JsonToObj(cacheData, &mapping)
	}

	if mapping.IsDelete == 1 {
		RedisUtil.HDel(config.UserConfig.UserManageKey, uidStr)
		return nil, errors.New("user deleted")
	}
	if mapping.IsDisable == 1 {
		return nil, errors.New("user disabled")
	}

	return &mapping, nil
}

// GetClaims 从上下文中获取已存的用户身份
func (a *authUtil) GetClaims(c *gin.Context) (*CustomClaims, bool) {
	val, ok := c.Get(ClaimsKey)
	if !ok {
		return nil, false
	}
	claims, ok := val.(*CustomClaims)
	return claims, ok
}

// SetClaims 写入上下文并同步兼容旧版 Key (user_id/user_code)
func (a *authUtil) SetClaims(c *gin.Context, claims *CustomClaims) {
	c.Set(ClaimsKey, claims)
	c.Set(config.UserConfig.ReqUserCodeKey, claims.Code)
	c.Set(config.UserConfig.ReqUserIdKey, claims.Id)
	c.Set(config.UserConfig.ReqUsernameKey, claims.Username)
	c.Set(config.UserConfig.ReqNicknameKey, claims.Nickname)
}
