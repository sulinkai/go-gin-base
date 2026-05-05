package util

import (
	"errors"
	"inuang/apps/api/models/user"
	"inuang/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var JwtUtil = jwtUtil{}

type jwtUtil struct{}

// CustomClaims 自定义JWT claims
type CustomClaims struct {
	Id           uint   `json:"id"`
	Code         string `json:"code"`
	Username     string `json:"username"`
	Nickname     string `json:"nickname"`
	Mobile       string `json:"mobile"`
	Avatar       string `json:"avatar"`
	IsMultipoint uint8  `json:"is_multipoint"`
	IsDisable    uint8  `json:"is_disable"`
	IsDelete     uint8  `json:"is_delete"`
	Key          string `json:"key"`
	jwt.RegisteredClaims
}

// GenerateToken 生成JWT
func (ju jwtUtil) GenerateToken(u user.User) (string, error) {
	claims := CustomClaims{
		Id:           u.ID,
		Code:         u.Code,
		Username:     u.Username,
		Nickname:     u.Nickname,
		Mobile:       u.Mobile,
		Avatar:       u.Avatar,
		IsMultipoint: u.IsMultipoint,
		IsDisable:    u.IsDisable,
		IsDelete:     u.IsDelete,
		Key:          "inuang",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 24小时过期
			Issuer:    "inuang",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Config.Secret))
}

// ParseToken 解析JWT
func (ju jwtUtil) ParseToken(tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Config.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
