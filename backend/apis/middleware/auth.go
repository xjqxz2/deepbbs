package middleware

import (
	"errors"
	"strings"

	"deepbbs/apis/responses"
	"deepbbs/internal/auth"
	"deepbbs/internal/user"

	"github.com/gin-gonic/gin"
)

// principalContextKey 是当前登录用户在 gin.Context 中的键名。
const principalContextKey = "deepbbs.principal"

// Auth 校验 Bearer Token 并把当前用户放入上下文。
//
// 鉴权流程：
//  1. 从 Authorization 头取出 Bearer Token；
//  2. 校验签名、issuer 与过期时间；
//  3. 回查用户是否存在（防止 Token 对应的用户被清理后仍可写）。
//
// 任一环节失败都会返回 40101 并终止后续处理器。
func Auth(issuer *auth.Issuer, users *user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			responses.Fail(c, responses.CodeUnauthenticated, "未登录：请在 Authorization 头提供 Bearer Token")
			c.Abort()
			return
		}

		claims, err := issuer.Verify(token)
		if err != nil {
			message := "登录状态无效，请重新登录"
			if errors.Is(err, auth.ErrTokenExpired) {
				message = "登录已过期，请重新登录"
			}
			responses.Fail(c, responses.CodeUnauthenticated, message)
			c.Abort()
			return
		}

		current, err := users.ByID(c.Request.Context(), claims.UserID)
		if err != nil {
			if errors.Is(err, user.ErrNotFound) {
				responses.Fail(c, responses.CodeUnauthenticated, "用户不存在或已注销")
				c.Abort()
				return
			}
			_ = c.Error(err)
			responses.Fail(c, responses.CodeInternal, "服务暂时不可用，请稍后重试")
			c.Abort()
			return
		}

		c.Set(principalContextKey, current)
		c.Next()
	}
}

// CurrentUser 返回鉴权中间件写入的当前用户。
// 只有在 Auth 之后的路由中调用才会成功。
func CurrentUser(c *gin.Context) (*user.User, bool) {
	value, exists := c.Get(principalContextKey)
	if !exists {
		return nil, false
	}
	current, ok := value.(*user.User)
	return current, ok
}

// bearerToken 解析 "Bearer <token>"。
// 允许大小写不敏感与多余空白，但必须恰好包含两部分。
func bearerToken(header string) (string, bool) {
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", false
	}
	return parts[1], true
}
