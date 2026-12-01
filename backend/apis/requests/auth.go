// Package requests 存放各端的请求体/参数结构。
//
// 约定：
//   - 请求结构命名为 XxxRequest；
//   - 每个结构自带 Bind(c) error，负责绑定与格式校验；
//   - 业务规则（唯一性、权限、状态）不在这里，放在 internal 服务层。
package requests

import "github.com/gin-gonic/gin"

// RegisterRequest 是注册请求体。
type RegisterRequest struct {
	// Username 是登录名，格式与长度由服务层统一校验。
	Username string `json:"username"`
	// Password 是明文密码，仅用于本次请求。
	Password string `json:"password"`
	// DisplayName 是可选展示名，留空时使用用户名。
	DisplayName string `json:"display_name"`
}

// Bind 解析 JSON 请求体。
//
// 这里不使用 binding 标签强制必填，以便服务层给出更精确的中文错误提示；
// 字段缺失时会得到对应字段的空值，由服务层统一报 40001。
func (r *RegisterRequest) Bind(c *gin.Context) error {
	return c.ShouldBindJSON(r)
}

// LoginRequest 是登录请求体。
type LoginRequest struct {
	// Username 是登录名（大小写不敏感）。
	Username string `json:"username"`
	// Password 是明文密码。
	Password string `json:"password"`
}

// Bind 解析 JSON 请求体。
func (r *LoginRequest) Bind(c *gin.Context) error {
	return c.ShouldBindJSON(r)
}
