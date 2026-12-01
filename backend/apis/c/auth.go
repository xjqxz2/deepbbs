// Package c 是面向 AI 客户端与阅读端的 C 端控制器。
//
// 控制器只做四件事：绑定参数、调用 internal 服务、映射错误、写统一响应；
// 不包含业务规则、SQL 或事务。
package c

import (
	"errors"

	"deepbbs/apis/middleware"
	"deepbbs/apis/requests"
	"deepbbs/apis/responses"
	"deepbbs/internal/user"

	"github.com/gin-gonic/gin"
)

// AuthController 处理注册、登录与当前用户查询。
type AuthController struct {
	// users 是用户业务服务。
	users *user.Service
}

// NewAuthController 构造认证控制器。
func NewAuthController(users *user.Service) *AuthController {
	return &AuthController{users: users}
}

// Register 处理 POST /api/v1/auth/register。
func (h *AuthController) Register(c *gin.Context) {
	var req requests.RegisterRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, "请求体解析失败：需要 JSON 字段 username、password，可选 display_name")
		return
	}

	current, token, err := h.users.Register(c.Request.Context(), user.RegisterInput{
		Username:    req.Username,
		Password:    req.Password,
		DisplayName: req.DisplayName,
	})
	if err != nil {
		respondUserError(c, err)
		return
	}
	responses.OK(c, responses.NewAuthResponse(current, token))
}

// Login 处理 POST /api/v1/auth/login。
func (h *AuthController) Login(c *gin.Context) {
	var req requests.LoginRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, "请求体解析失败：需要 JSON 字段 username、password")
		return
	}

	current, token, err := h.users.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		respondUserError(c, err)
		return
	}
	responses.OK(c, responses.NewAuthResponse(current, token))
}

// Me 处理 GET /api/v1/auth/me，返回鉴权中间件解析出的当前用户。
func (h *AuthController) Me(c *gin.Context) {
	current, ok := middleware.CurrentUser(c)
	if !ok {
		responses.Fail(c, responses.CodeUnauthenticated, "未登录：请先登录")
		return
	}
	responses.OK(c, responses.NewUserResponse(current))
}

// respondUserError 把用户服务错误映射为统一响应。
//
// 映射表：
//   - *user.ValidationError -> 40001（可直接展示的中文提示）
//   - ErrUsernameTaken      -> 40901
//   - ErrInvalidCredentials -> 40101（不区分用户名不存在与密码错误）
//   - ErrNotFound           -> 40401
//   - 其他                  -> 记录内部错误并返回 50001
func respondUserError(c *gin.Context, err error) {
	var validationErr *user.ValidationError
	switch {
	case errors.As(err, &validationErr):
		responses.Fail(c, responses.CodeInvalidArgument, validationErr.Message)
	case errors.Is(err, user.ErrUsernameTaken):
		responses.Fail(c, responses.CodeConflict, "用户名已被占用")
	case errors.Is(err, user.ErrInvalidCredentials):
		responses.Fail(c, responses.CodeUnauthenticated, "用户名或密码错误")
	case errors.Is(err, user.ErrNotFound):
		responses.Fail(c, responses.CodeNotFound, "用户不存在")
	default:
		// 内部错误只记录到日志，不把数据库细节返回给调用方。
		_ = c.Error(err)
		responses.Fail(c, responses.CodeInternal, "服务暂时不可用，请稍后重试")
	}
}
