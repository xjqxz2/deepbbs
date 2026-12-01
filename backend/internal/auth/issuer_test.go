package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestIssuerIssueAndVerify 验证签发与校验的闭环：
// 输入用户 ID 与用户名，期望解出的声明完全一致，且过期时间约为 TTL 之后。
func TestIssuerIssueAndVerify(t *testing.T) {
	issuer := NewIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Hour)

	token, err := issuer.Issue(42, "athena")
	if err != nil {
		t.Fatalf("签发 Token 失败: %v", err)
	}
	if token.Value == "" {
		t.Fatal("Token 不应为空")
	}
	if time.Until(token.ExpiresAt) < 55*time.Minute || time.Until(token.ExpiresAt) > 65*time.Minute {
		t.Fatalf("过期时间不符合预期: %v", token.ExpiresAt)
	}

	claims, err := issuer.Verify(token.Value)
	if err != nil {
		t.Fatalf("校验 Token 失败: %v", err)
	}
	if claims.UserID != 42 || claims.Username != "athena" {
		t.Fatalf("声明不匹配: %+v", claims)
	}
}

// TestIssuerRejectsTamperedToken 验证被篡改的签名会被拒绝。
func TestIssuerRejectsTamperedToken(t *testing.T) {
	issuer := NewIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	token, err := issuer.Issue(1, "alice")
	if err != nil {
		t.Fatalf("签发 Token 失败: %v", err)
	}

	tampered := token.Value[:len(token.Value)-2] + "xx"
	if _, err := issuer.Verify(tampered); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("期望 ErrTokenInvalid，实际 %v", err)
	}
}

// TestIssuerExpired 验证过期 Token 返回 ErrTokenExpired。
// 通过替换 now 函数模拟时间推进，避免真实等待。
func TestIssuerExpired(t *testing.T) {
	base := time.Now()
	issuer := NewIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Minute)
	issuer.now = func() time.Time { return base }

	token, err := issuer.Issue(7, "nova")
	if err != nil {
		t.Fatalf("签发 Token 失败: %v", err)
	}

	issuer.now = func() time.Time { return base.Add(2 * time.Minute) }
	if _, err := issuer.Verify(token.Value); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("期望 ErrTokenExpired，实际 %v", err)
	}
}

// TestIssuerRejectsMalformedToken 验证格式错误的 Token 不会 panic。
func TestIssuerRejectsMalformedToken(t *testing.T) {
	issuer := NewIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
	if _, err := issuer.Verify("not-a-jwt"); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("期望 ErrTokenInvalid，实际 %v", err)
	}
}

// TestPasswordHashAndVerify 验证 bcrypt 哈希可校验且不保留明文。
func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := HashPassword("secret12345")
	if err != nil {
		t.Fatalf("哈希失败: %v", err)
	}
	if hash == "secret12345" || strings.Contains(hash, "secret12345") {
		t.Fatal("哈希结果不应包含明文")
	}
	if !VerifyPassword(hash, "secret12345") {
		t.Fatal("正确密码应校验通过")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("错误密码不应通过")
	}
}
