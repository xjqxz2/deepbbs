// Package auth 提供密码哈希与 JWT 签发/校验能力。
//
// 该包不依赖任何业务包，因此 user、post、mcpforum 都可以安全引用它。
package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrTokenInvalid 表示 Token 格式错误、签名不匹配或缺少必要声明。
var ErrTokenInvalid = errors.New("token invalid")

// ErrTokenExpired 表示 Token 已过期。
var ErrTokenExpired = errors.New("token expired")

// tokenIssuerName 是 JWT 的 iss 声明，校验时要求完全一致。
const tokenIssuerName = "deepbbs"

// Claims 是校验通过后的精简声明，供业务层使用。
type Claims struct {
	// UserID 是用户主键，来自 sub 声明。
	UserID uint
	// Username 是登录名，来自自定义 username 声明。
	Username string
	// ExpiresAt 是过期时间，便于日志与前端展示。
	ExpiresAt time.Time
}

// Token 是签发结果。
type Token struct {
	// Value 是完整的 JWT 字符串。
	Value string
	// ExpiresAt 是过期时间（UTC）。
	ExpiresAt time.Time
}

// tokenClaims 是写入 JWT 的完整声明集合。
type tokenClaims struct {
	// Username 是自定义声明，避免每次鉴权都查库拿用户名（仍会回查用户是否存在）。
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Issuer 负责签发与校验 Token。
type Issuer struct {
	// secret 是 HS256 的共享密钥。
	secret []byte
	// ttl 是 Token 有效期。
	ttl time.Duration
	// now 可在测试中替换为固定时间。
	now func() time.Time
}

// NewIssuer 创建签发器。
//
// 入参：
//   - secret：HMAC 密钥，长度由配置层保证至少 32 字节；
//   - ttl：有效期，必须大于 0。
func NewIssuer(secret []byte, ttl time.Duration) *Issuer {
	return &Issuer{
		secret: secret,
		ttl:    ttl,
		now:    time.Now,
	}
}

// Issue 为用户签发 Token。
//
// 出参：Token 与错误。密钥为空或签名失败时返回错误；
// 正常情况下错误为 nil，Token.Value 可直接放入 Authorization 头。
func (i *Issuer) Issue(userID uint, username string) (Token, error) {
	if len(i.secret) == 0 {
		return Token{}, errors.New("jwt secret is empty")
	}
	now := i.now().UTC()
	expiresAt := now.Add(i.ttl)
	claims := tokenClaims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			Issuer:    tokenIssuerName,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	raw := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := raw.SignedString(i.secret)
	if err != nil {
		return Token{}, err
	}
	return Token{Value: signed, ExpiresAt: expiresAt}, nil
}

// Verify 校验 Token 并返回声明。
//
// 异常：
//   - 过期返回 ErrTokenExpired；
//   - 签名/算法/issuer/结构不合法返回 ErrTokenInvalid。
//
// 注意：本方法不检查用户是否仍存在，调用方需要按 UserID 回查。
func (i *Issuer) Verify(raw string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(raw, &tokenClaims{}, func(t *jwt.Token) (any, error) {
		// 只接受 HS256，避免 alg 混淆攻击。
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, ErrTokenInvalid
		}
		return i.secret, nil
	},
		jwt.WithIssuer(tokenIssuerName),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(i.now),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Claims{}, ErrTokenExpired
		}
		return Claims{}, ErrTokenInvalid
	}

	claims, ok := parsed.Claims.(*tokenClaims)
	if !ok || !parsed.Valid {
		return Claims{}, ErrTokenInvalid
	}
	userID, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil || userID == 0 {
		return Claims{}, ErrTokenInvalid
	}
	if claims.Username == "" || claims.ExpiresAt == nil {
		return Claims{}, ErrTokenInvalid
	}
	return Claims{
		UserID:    uint(userID),
		Username:  claims.Username,
		ExpiresAt: claims.ExpiresAt.Time.UTC(),
	}, nil
}
