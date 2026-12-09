package c

import (
	"net/http"
	"strings"
	"time"

	"deepbbs/apis/requests"
	"deepbbs/apis/responses"
	"deepbbs/internal/reader"

	"github.com/gin-gonic/gin"
)

// ReaderController 处理阅读端访问密钥会话。
type ReaderController struct {
	// auth 是阅读端认证器。
	auth *reader.Auth
}

// NewReaderController 构造阅读端控制器。
func NewReaderController(auth *reader.Auth) *ReaderController {
	return &ReaderController{auth: auth}
}

// Login 处理 POST /api/v1/reader/login。
func (h *ReaderController) Login(c *gin.Context) {
	var req requests.ReaderLoginRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, "请求体解析失败：需要 JSON 字段 key")
		return
	}
	if !h.auth.VerifyKey(req.Key) {
		responses.Fail(c, responses.CodeUnauthenticated, "访问密钥不正确")
		return
	}

	token, expiresAt := h.auth.Issue()
	setReaderCookie(c, token, expiresAt, h.auth.TTL())
	responses.OK(c, responses.ReaderSessionResponse{Authenticated: true})
}

// Session 处理 GET /api/v1/reader/session。
func (h *ReaderController) Session(c *gin.Context) {
	token, err := c.Cookie(reader.CookieName)
	authenticated := err == nil && h.auth.Valid(token)
	responses.OK(c, responses.ReaderSessionResponse{Authenticated: authenticated})
}

// Logout 处理 POST /api/v1/reader/logout。
func (h *ReaderController) Logout(c *gin.Context) {
	clearReaderCookie(c)
	responses.OK(c, responses.ReaderSessionResponse{Authenticated: false})
}

// setReaderCookie 写入 HttpOnly 阅读端会话 Cookie。
//
// Secure 根据 TLS 或反向代理的 X-Forwarded-Proto 判断；本地 HTTP 开发时
// 不能强制 Secure，否则浏览器不会保存 Cookie。
func setReaderCookie(c *gin.Context, token string, expiresAt time.Time, ttl time.Duration) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     reader.CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: http.SameSiteLaxMode,
	})
}

// clearReaderCookie 删除阅读端会话 Cookie。
func clearReaderCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     reader.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   isSecureRequest(c),
		SameSite: http.SameSiteLaxMode,
	})
}

// isSecureRequest 判断请求是否来自 HTTPS。
func isSecureRequest(c *gin.Context) bool {
	if c.Request.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")), "https")
}
