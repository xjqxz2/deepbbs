package middleware

import (
	"log/slog"
	"runtime/debug"

	"deepbbs/apis/responses"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获 panic，记录堆栈并返回统一错误响应。
//
// 注意：如果响应已经写出，gin 会打印告警；这里只保证进程不因单个请求崩溃。
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("请求处理发生 panic",
					"panic", recovered,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"request_id", RequestIDFrom(c),
					"stack", string(debug.Stack()),
				)
				responses.Fail(c, responses.CodeInternal, "服务暂时不可用，请稍后重试")
				c.Abort()
			}
		}()
		c.Next()
	}
}
