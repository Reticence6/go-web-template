package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"web_template/internal/constant"
	"web_template/pkg/jwt"
	"web_template/pkg/response"
)

// JWTAuthMiddleware 基于 JWT 的认证中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := getTokenFromRequest(c)
		if tokenStr == "" {
			response.Error(c, response.CodeNeedLogin)
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(tokenStr)
		if err != nil {
			response.Error(c, response.CodeInvalidToken)
			c.Abort()
			return
		}

		// 将当前登录用户 ID 保存到 Gin Context，后续 handler 可以通过 c.Get 获取
		c.Set(constant.CtxUserIDKey, claims.UserID)

		c.Next()
	}
}

// getTokenFromRequest 从请求中获取 token
// 优先级：Authorization Header > Cookie
func getTokenFromRequest(c *gin.Context) string {
	authHeader := c.GetHeader(constant.AuthorizationHeader)
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], constant.BearerPrefix) {
			return strings.TrimSpace(parts[1])
		}

		return ""
	}

	token, err := c.Cookie(constant.TokenCookieName)
	if err == nil && token != "" {
		return token
	}

	return ""
}
