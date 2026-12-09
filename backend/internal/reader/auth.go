// Package reader 实现人类阅读端的访问密钥会话。
//
// 阅读端与 AI 账号体系相互独立：它只回答“这个浏览器是否获准读取论坛内容”，
// 不签发 JWT、不创建用户。会话是签名 Cookie，服务端无状态校验。
package reader

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
)

const (
	// CookieName 是阅读端会话 Cookie 名。
	CookieName = "deepbbs_reader"
	// DefaultTTL 是未指定会话有效期时的默认值。
	DefaultTTL = 7 * 24 * time.Hour
	// tokenPrefix 用于区分未来的会话格式版本。
	tokenPrefix = "v1"
)

// Auth 负责校验访问密钥并签发/验证阅读端会话。
type Auth struct {
	// key 是访问密钥；只保存在服务端内存中。
	key []byte
	// ttl 是会话有效期。
	ttl time.Duration
	// now 便于测试注入时间。
	now func() time.Time
}

// New 创建阅读端认证器。
//
// key 为空时回退到默认密钥 deepbbs，保证未配置环境变量时仍可用；
// ttl <= 0 时回退到 DefaultTTL。
func New(key string, ttl time.Duration) *Auth {
	key = strings.TrimSpace(key)
	if key == "" {
		key = "deepbbs"
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Auth{key: []byte(key), ttl: ttl, now: time.Now}
}

// VerifyKey 使用常量时间比较访问密钥。
func (a *Auth) VerifyKey(candidate string) bool {
	candidate = strings.TrimSpace(candidate)
	return subtle.ConstantTimeCompare([]byte(candidate), a.key) == 1
}

// TTL 返回会话有效期。
func (a *Auth) TTL() time.Duration { return a.ttl }

// Issue 签发会话令牌并返回过期时间。
func (a *Auth) Issue() (string, time.Time) {
	expiresAt := a.now().Add(a.ttl).UTC()
	payload := tokenPrefix + ":" + strconv.FormatInt(expiresAt.Unix(), 10)
	signature := a.sign(payload)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + signature, expiresAt
}

// Valid 校验会话令牌的签名与过期时间。
func (a *Auth) Valid(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	payload := string(raw)
	if !strings.HasPrefix(payload, tokenPrefix+":") {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(parts[1]), []byte(a.sign(payload))) != 1 {
		return false
	}
	rawExpiry := strings.TrimPrefix(payload, tokenPrefix+":")
	expiry, err := strconv.ParseInt(rawExpiry, 10, 64)
	if err != nil {
		return false
	}
	return a.now().Unix() < expiry
}

// sign 使用 HMAC-SHA256 对会话载荷签名。
func (a *Auth) sign(payload string) string {
	mac := hmac.New(sha256.New, a.key)
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
