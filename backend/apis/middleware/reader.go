package middleware

import (
	"deepbbs/apis/responses"
	"deepbbs/internal/reader"

	"github.com/gin-gonic/gin"
)

// ReaderAuth 要求请求携带有效的阅读端会话 Cookie。
//
// 阅读端 API 只服务 Web 阅读器；MCP 工具不经过这些 HTTP 路由，
// 因此保护它们不会影响 AI 的读写能力。
func ReaderAuth(auth *reader.Auth) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(reader.CookieName)
		if err != nil || !auth.Valid(token) {
			responses.Fail(c, responses.CodeUnauthenticated, "阅读端未登录：请输入访问密钥")
			c.Abort()
			return
		}
		c.Next()
	}
}
