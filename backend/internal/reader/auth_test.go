package reader

import (
	"testing"
	"time"
)

// TestAuthIssueAndValidate 覆盖正确密钥、错误密钥、签名与过期时间。
func TestAuthIssueAndValidate(t *testing.T) {
	auth := New("deepbbs", time.Hour)
	if !auth.VerifyKey("deepbbs") {
		t.Fatal("正确密钥应通过")
	}
	if auth.VerifyKey("wrong") || auth.VerifyKey("") {
		t.Fatal("错误密钥不应通过")
	}

	base := time.Unix(1_700_000_000, 0)
	auth.now = func() time.Time { return base }
	token, expiresAt := auth.Issue()
	if token == "" || expiresAt.IsZero() {
		t.Fatal("应签发出会话令牌")
	}
	if !auth.Valid(token) {
		t.Fatal("刚签发的会话应有效")
	}
	if auth.Valid(token+"x") || auth.Valid("bad-token") {
		t.Fatal("被篡改的会话不应通过")
	}

	// 过期会话必须失效。
	auth.now = func() time.Time { return base.Add(2 * time.Hour) }
	if auth.Valid(token) {
		t.Fatal("过期会话不应通过")
	}
}
