package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// AccessLog 记录每个请求的核心指标。
//
// 日志字段包含方法、路径、状态码、耗时、客户端 IP 与 request id；
// 不记录请求体/响应体，避免泄露密码与 Token。
// 日志级别：5xx -> Error，4xx -> Warn，其余 -> Info。
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)

		attrs := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", latency.Milliseconds(),
			"ip", c.ClientIP(),
			"request_id", RequestIDFrom(c),
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, "err", c.Errors.String())
		}

		switch status := c.Writer.Status(); {
		case status >= 500:
			logger.Error("http 请求失败", attrs...)
		case status >= 400:
			logger.Warn("http 请求被拒绝", attrs...)
		default:
			logger.Info("http 请求", attrs...)
		}
	}
}
