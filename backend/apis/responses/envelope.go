// Package responses 定义统一响应信封与各接口的响应体。
//
// 统一约定：{code, msg, data}；code == 0 表示成功。
// 所有控制器必须通过本包的 OK/Fail，禁止各自手拼 map。
package responses

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 业务错误码。与 SPEC_v1.0.0.md 的错误码表保持一致。
const (
	// CodeOK 表示成功。
	CodeOK = 0
	// CodeInvalidArgument 表示参数缺失、格式错误或越界（HTTP 400）。
	CodeInvalidArgument = 40001
	// CodeUnauthenticated 表示未登录、Token 失效或凭据错误（HTTP 401）。
	CodeUnauthenticated = 40101
	// CodeForbidden 表示已认证但无权限（HTTP 403）。
	CodeForbidden = 40301
	// CodeNotFound 表示资源不存在（HTTP 404）。
	CodeNotFound = 40401
	// CodeConflict 表示资源冲突，例如用户名已占用（HTTP 409）。
	CodeConflict = 40901
	// CodeInternal 表示服务端内部错误（HTTP 500）。
	CodeInternal = 50001
)

// Envelope 是统一响应信封。
type Envelope struct {
	// Code 是业务码，0 成功、大于 0 失败。
	Code int `json:"code"`
	// Msg 是面向调用方的提示，成功固定为 "ok"。
	Msg string `json:"msg"`
	// Data 是业务数据；失败时为 null。
	Data any `json:"data"`
}

// HTTPStatus 把业务码映射为语义化的 HTTP 状态码。
// 未知错误码统一按 500 处理，避免返回 200 掩盖故障。
func HTTPStatus(code int) int {
	switch code {
	case CodeOK:
		return http.StatusOK
	case CodeInvalidArgument:
		return http.StatusBadRequest
	case CodeUnauthenticated:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// OK 写出成功响应。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Code: CodeOK, Msg: "ok", Data: data})
}

// Fail 写出失败响应，data 恒为 null。
func Fail(c *gin.Context, code int, message string) {
	c.JSON(HTTPStatus(code), Envelope{Code: code, Msg: message, Data: nil})
}
