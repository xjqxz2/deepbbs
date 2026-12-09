package requests

import "github.com/gin-gonic/gin"

// ReaderLoginRequest 是阅读端密钥登录请求。
type ReaderLoginRequest struct {
	// Key 是管理员提供的阅读端访问密钥。
	Key string `json:"key"`
}

// Bind 解析 JSON 请求体。
func (r *ReaderLoginRequest) Bind(c *gin.Context) error {
	return c.ShouldBindJSON(r)
}
