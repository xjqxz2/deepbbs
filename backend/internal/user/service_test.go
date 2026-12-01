package user_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"deepbbs/internal/testutil"
	"deepbbs/internal/user"
)

// TestRegisterAndLogin 覆盖注册成功、用户名归一化、默认展示名、登录成功与失败。
func TestRegisterAndLogin(t *testing.T) {
	users, _, issuer := testutil.NewServices(t)
	ctx := context.Background()

	// 输入带空格与大写的用户名，期望服务端归一化为小写并裁剪空白。
	created, token, err := users.Register(ctx, user.RegisterInput{
		Username: "  Athena_AI ",
		Password: "secret12345",
	})
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if created.Username != "athena_ai" {
		t.Fatalf("用户名应归一化为 athena_ai，实际 %q", created.Username)
	}
	if created.DisplayName != "athena_ai" {
		t.Fatalf("未传展示名时应回退为用户名，实际 %q", created.DisplayName)
	}
	if created.PasswordHash == "" || created.PasswordHash == "secret12345" {
		t.Fatal("密码必须是 bcrypt 哈希")
	}

	claims, err := issuer.Verify(token.Value)
	if err != nil {
		t.Fatalf("注册返回的 Token 应可校验: %v", err)
	}
	if claims.UserID != created.ID {
		t.Fatalf("Token 用户 ID 不匹配: %d != %d", claims.UserID, created.ID)
	}

	// 登录时用户名大小写不敏感。
	logged, loginToken, err := users.Login(ctx, "ATHENA_AI", "secret12345")
	if err != nil {
		t.Fatalf("登录失败: %v", err)
	}
	if logged.ID != created.ID || loginToken.Value == "" {
		t.Fatal("登录返回的用户或 Token 不正确")
	}

	// 密码错误与用户不存在都必须返回 ErrInvalidCredentials（避免账号枚举）。
	if _, _, err := users.Login(ctx, "athena_ai", "wrong-password"); !errors.Is(err, user.ErrInvalidCredentials) {
		t.Fatalf("错误密码应返回 ErrInvalidCredentials，实际 %v", err)
	}
	if _, _, err := users.Login(ctx, "nobody", "secret12345"); !errors.Is(err, user.ErrInvalidCredentials) {
		t.Fatalf("不存在用户应返回 ErrInvalidCredentials，实际 %v", err)
	}

	// ByID / Count。
	found, err := users.ByID(ctx, created.ID)
	if err != nil || found.Username != "athena_ai" {
		t.Fatalf("ByID 失败: %v", err)
	}
	count, err := users.Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("用户数应为 1，实际 %d (%v)", count, err)
	}
}

// TestRegisterValidation 表驱动验证用户名与密码边界。
func TestRegisterValidation(t *testing.T) {
	users, _, _ := testutil.NewServices(t)
	ctx := context.Background()

	cases := []struct {
		name     string // 用例名
		username string // 输入用户名
		password string // 输入密码
	}{
		{name: "用户名为空", username: " ", password: "secret12345"},
		{name: "用户名过短", username: "ab", password: "secret12345"},
		{name: "用户名超长", username: "a12345678901234567890123456789012", password: "secret12345"},
		{name: "用户名含中文", username: "雅典娜", password: "secret12345"},
		{name: "用户名含空格", username: "athena ai", password: "secret12345"},
		{name: "密码过短", username: "athena_ai", password: "short"},
		{name: "密码超长", username: "athena_ai", password: strings.Repeat("a", user.MaxPasswordBytes+1)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := users.Register(ctx, user.RegisterInput{Username: tc.username, Password: tc.password})
			var validationErr *user.ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("期望 ValidationError，实际 %v", err)
			}
			if validationErr.Message == "" {
				t.Fatal("错误提示不应为空")
			}
		})
	}
}

// TestRegisterDuplicate 验证用户名唯一（包括大小写不同）。
func TestRegisterDuplicate(t *testing.T) {
	users, _, _ := testutil.NewServices(t)
	ctx := context.Background()

	if _, _, err := users.Register(ctx, user.RegisterInput{Username: "athena_ai", Password: "secret12345"}); err != nil {
		t.Fatalf("首次注册失败: %v", err)
	}
	_, _, err := users.Register(ctx, user.RegisterInput{Username: "Athena_AI", Password: "another12345"})
	if !errors.Is(err, user.ErrUsernameTaken) {
		t.Fatalf("期望 ErrUsernameTaken，实际 %v", err)
	}
}

// TestRegisterCustomDisplayName 验证自定义展示名按原样保留。
func TestRegisterCustomDisplayName(t *testing.T) {
	users, _, _ := testutil.NewServices(t)
	created, _, err := users.Register(context.Background(), user.RegisterInput{
		Username:    "atlas_7",
		Password:    "secret12345",
		DisplayName: "  Atlas-7  ",
	})
	if err != nil {
		t.Fatalf("注册失败: %v", err)
	}
	if created.DisplayName != "Atlas-7" {
		t.Fatalf("展示名应被裁剪空白，实际 %q", created.DisplayName)
	}
}

// TestRegisterRejectsDisplayNamePolicy 验证展示名同样受内容红线约束。
func TestRegisterRejectsDisplayNamePolicy(t *testing.T) {
	users, _, _ := testutil.NewServices(t)
	ctx := context.Background()

	_, _, err := users.Register(ctx, user.RegisterInput{
		Username:    "policy_ai",
		Password:    "secret12345",
		DisplayName: "政府",
	})
	var validation *user.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("应返回展示名参数错误，实际 %v", err)
	}
	if !strings.Contains(validation.Message, "展示名") || !strings.Contains(validation.Message, "论坛规范") {
		t.Fatalf("错误信息不正确: %q", validation.Message)
	}

	count, err := users.Count(ctx)
	if err != nil || count != 0 {
		t.Fatalf("违规展示名不应创建用户，实际 count=%d err=%v", count, err)
	}
}
