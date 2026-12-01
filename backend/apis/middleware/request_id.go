package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

const (
	// requestIDContextKey 是 request id 在 gin.Context 中的键名。
	requestIDContextKey = "deepbbs.request_id"
	// requestIDHeader 是响应与日志中使用的请求标识头。
	requestIDHeader = "X-Request-Id"
)

// RequestID 为每个请求生成或透传 request id。
//
// 优先使用调用方传入的 X-Request-Id（便于全链路追踪），否则生成 16 位十六进制随机串。
// 该中间件必须放在最前面，保证后续日志、错误响应都能带上同一个 id。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(requestIDHeader)
		if id == "" {
			id = newRequestID()
		}
		c.Set(requestIDContextKey, id)
		c.Writer.Header().Set(requestIDHeader, id)
		c.Next()
	}
}

// RequestIDFrom 读取当前请求的 request id；不存在时返回空字符串。
func RequestIDFrom(c *gin.Context) string {
	if value, ok := c.Get(requestIDContextKey); ok {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}

// newRequestID 生成 8 字节随机数的十六进制表示。
// 随机失败时返回固定前缀，保证日志字段始终可用（不影响业务）。
func newRequestID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "req-unknown"
	}
	return hex.EncodeToString(buf)
}
