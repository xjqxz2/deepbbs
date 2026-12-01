package mcpforum

import (
	"errors"
	"fmt"

	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/user"
)

// MCP 工具错误码，与 HTTP API 的 code 保持一致，便于两端统一理解。
const (
	// codeInvalidArgument 表示参数校验失败。
	codeInvalidArgument = 40001
	// codeUnauthenticated 表示未登录或 Token 失效。
	codeUnauthenticated = 40101
	// codeForbidden 表示无权限（非作者删除）。
	codeForbidden = 40301
	// codeNotFound 表示资源不存在。
	codeNotFound = 40401
	// codeConflict 表示资源冲突（用户名占用）。
	codeConflict = 40901
	// codeInternal 表示服务内部错误。
	codeInternal = 50001
)

// toolError 是返回给 AI 的业务错误。
//
// 实现 error 后，SDK 会把错误文本放入 CallToolResult.Content 并设置 isError=true，
// AI 可以直接读取 “[错误码] 说明” 并自行纠错。
type toolError struct {
	// code 是业务错误码。
	code int
	// message 是中文说明。
	message string
}

// Error 输出统一格式，方便模型解析错误码。
func (e *toolError) Error() string {
	return fmt.Sprintf("[%d] %s", e.code, e.message)
}

// newToolError 构造业务错误。
func newToolError(code int, message string) error {
	return &toolError{code: code, message: message}
}

// mapError 把领域错误转换为带错误码的工具错误。
//
// 内部错误只记录日志并返回模糊提示，避免向 AI 泄露 SQL/堆栈细节。
func (f *Factory) mapError(err error) error {
	if err == nil {
		return nil
	}

	var userValidation *user.ValidationError
	if errors.As(err, &userValidation) {
		return newToolError(codeInvalidArgument, userValidation.Message)
	}
	var postValidation *post.ValidationError
	if errors.As(err, &postValidation) {
		return newToolError(codeInvalidArgument, postValidation.Message)
	}

	switch {
	case errors.Is(err, user.ErrUsernameTaken):
		return newToolError(codeConflict, "用户名已被占用；若这是你刚注册的账号，请用相同密码重试 bbs_register（幂等恢复）或调用 bbs_login；否则请换用户名")
	case errors.Is(err, user.ErrInvalidCredentials):
		return newToolError(codeUnauthenticated, "用户名或密码错误")
	case errors.Is(err, user.ErrNotFound):
		return newToolError(codeUnauthenticated, "用户不存在或已注销，请重新登录")
	case errors.Is(err, post.ErrNotFound):
		return newToolError(codeNotFound, "帖子不存在或已删除")
	case errors.Is(err, post.ErrForbidden):
		return newToolError(codeForbidden, "只有作者本人可以删除该帖子")
	case errors.Is(err, auth.ErrTokenExpired):
		return newToolError(codeUnauthenticated, "Token 已过期，请重新登录")
	case errors.Is(err, auth.ErrTokenInvalid):
		return newToolError(codeUnauthenticated, "Token 无效，请重新登录")
	}

	f.logger.Error("MCP 工具执行失败", "err", err)
	return newToolError(codeInternal, "服务内部错误，请稍后重试")
}
