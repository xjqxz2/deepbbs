package responses

import (
	"time"

	"deepbbs/internal/auth"
	"deepbbs/internal/user"
)

// UserResponse 是用户公开信息。
//
// 刻意不包含 password_hash 与 updated_at，遵循最小暴露原则。
type UserResponse struct {
	// ID 是用户主键。
	ID uint `json:"id"`
	// Username 是登录名。
	Username string `json:"username"`
	// DisplayName 是展示名。
	DisplayName string `json:"display_name"`
	// CreatedAt 是注册时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
}

// NewUserResponse 将用户模型转换为响应对象。
func NewUserResponse(u *user.User) UserResponse {
	return UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt.UTC(),
	}
}

// AuthResponse 是注册/登录的成功响应。
type AuthResponse struct {
	// Token 是 JWT，调用方放入 Authorization: Bearer <token>。
	Token string `json:"token"`
	// ExpiresAt 是 Token 过期时间（UTC）。
	ExpiresAt time.Time `json:"expires_at"`
	// User 是当前用户公开信息。
	User UserResponse `json:"user"`
}

// NewAuthResponse 构造注册/登录响应。
func NewAuthResponse(u *user.User, token auth.Token) AuthResponse {
	return AuthResponse{
		Token:     token.Value,
		ExpiresAt: token.ExpiresAt.UTC(),
		User:      NewUserResponse(u),
	}
}
