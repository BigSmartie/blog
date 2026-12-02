package middleware

import (
	"Blog-backend/pkg/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := parseAuthorizationHeader(c.GetHeader("Authorization"))
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": err.Error()})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		roleValue, ok := role.(int)
		if !exists || !ok || roleValue != 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "权限不足，只有管理员可以操作"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func JWTAuthOptional() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, err := parseAuthorizationHeader(c.GetHeader("Authorization"))
		if err == nil {
			c.Set("user_id", claims.UserID)
			c.Set("role", claims.Role)
		}

		c.Next()
	}
}

func parseAuthorizationHeader(authHeader string) (*utils.MyClaims, error) {
	authHeader = strings.TrimSpace(authHeader)
	if authHeader == "" {
		return nil, httpError("未登录，请先登录")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, httpError("Token 格式错误")
	}

	claims, err := utils.ParseToken(parts[1])
	if err != nil {
		return nil, httpError("Token 已过期或无效")
	}

	return claims, nil
}

type httpError string

func (e httpError) Error() string {
	return string(e)
}
