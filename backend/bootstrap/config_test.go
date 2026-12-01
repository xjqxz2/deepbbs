package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// writeConfig 在临时目录写入 YAML 配置文件并返回路径。
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入测试配置失败: %v", err)
	}
	return path
}

// validConfigYAML 是一份最小可用配置；jwt_secret 固定为 32 字节。
const validConfigYAML = `
app:
  name: deepbbs-test
  env: test
  base_url: "http://127.0.0.1:18080"
server:
  addr: "127.0.0.1:18080"
  mode: test
  read_timeout: 5s
  write_timeout: 10s
  idle_timeout: 30s
  shutdown_timeout: 5s
  cors_origins:
    - "http://localhost:3000"
database:
  path: "data/test.db"
  auto_migrate: true
auth:
  jwt_secret: "0123456789abcdef0123456789abcdef"
  token_ttl: 1h
log:
  level: debug
  format: text
mcp:
  enabled: true
`

// TestLoadConfigFromFileAndFlags 验证配置加载、命令行覆盖与命令解析。
func TestLoadConfigFromFileAndFlags(t *testing.T) {
	t.Setenv("DEEPBBS_ENV", "")
	t.Setenv("DEEPBBS_ADDR", "")
	t.Setenv("DEEPBBS_DB_PATH", "")
	t.Setenv("DEEPBBS_JWT_SECRET", "")

	path := writeConfig(t, validConfigYAML)
	cfg, err := LoadConfig([]string{"serve", "-config", path})
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if cfg.Command != CommandServe {
		t.Fatalf("命令应为 serve，实际 %q", cfg.Command)
	}
	if cfg.App.Name != "deepbbs-test" || cfg.Server.Addr != "127.0.0.1:18080" {
		t.Fatalf("配置字段读取不正确: %+v", cfg)
	}
	if cfg.Auth.TokenTTL.Std() != time.Hour {
		t.Fatalf("Token TTL 应为 1h，实际 %v", cfg.Auth.TokenTTL.Std())
	}
	if cfg.SecretGenerated {
		t.Fatal("已在文件中提供密钥时不应生成临时密钥")
	}
	if len(cfg.Server.CorsOrigins) != 1 || cfg.Server.CorsOrigins[0] != "http://localhost:3000" {
		t.Fatalf("CORS 配置不正确: %v", cfg.Server.CorsOrigins)
	}

	// 命令行参数优先级最高。
	cfg, err = LoadConfig([]string{"mcp", "-config", path, "-addr", "127.0.0.1:19999", "-db", "custom.db"})
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if cfg.Command != CommandMCP {
		t.Fatalf("命令应为 mcp，实际 %q", cfg.Command)
	}
	if cfg.Server.Addr != "127.0.0.1:19999" || cfg.Database.Path != "custom.db" {
		t.Fatalf("命令行覆盖未生效: %+v", cfg)
	}
}

// TestLoadConfigEnvOverrides 验证环境变量优先级与解析错误。
func TestLoadConfigEnvOverrides(t *testing.T) {
	path := writeConfig(t, validConfigYAML)
	t.Setenv("DEEPBBS_ADDR", "127.0.0.1:18888")
	t.Setenv("DEEPBBS_LOG_LEVEL", "warn")
	t.Setenv("DEEPBBS_CORS_ORIGINS", "http://a.example.com, http://b.example.com")

	cfg, err := LoadConfig([]string{"serve", "-config", path})
	if err != nil {
		t.Fatalf("加载配置失败: %v", err)
	}
	if cfg.Server.Addr != "127.0.0.1:18888" || cfg.Log.Level != "warn" {
		t.Fatalf("环境变量覆盖未生效: %+v", cfg)
	}
	if len(cfg.Server.CorsOrigins) != 2 || cfg.Server.CorsOrigins[1] != "http://b.example.com" {
		t.Fatalf("CORS 环境变量解析不正确: %v", cfg.Server.CorsOrigins)
	}

	// 非法的布尔值应直接报错，而不是静默忽略。
	t.Setenv("DEEPBBS_AUTO_MIGRATE", "maybe")
	if _, err := LoadConfig([]string{"serve", "-config", path}); err == nil {
		t.Fatal("非法布尔值应返回错误")
	}
}

// TestLoadConfigValidation 验证命令与安全相关的启动校验。
func TestLoadConfigValidation(t *testing.T) {
	t.Setenv("DEEPBBS_ENV", "")

	path := writeConfig(t, validConfigYAML)
	if _, err := LoadConfig([]string{"unknown", "-config", path}); err == nil {
		t.Fatal("未知命令应返回错误")
	}

	// 生产环境未提供密钥必须启动失败。
	prodConfig := strings.Replace(validConfigYAML, "env: test", "env: prod", 1)
	prodConfig = strings.Replace(prodConfig, `jwt_secret: "0123456789abcdef0123456789abcdef"`, `jwt_secret: ""`, 1)
	prodPath := writeConfig(t, prodConfig)
	if _, err := LoadConfig([]string{"serve", "-config", prodPath}); err == nil {
		t.Fatal("生产环境缺少 JWT 密钥应返回错误")
	}

	// 开发环境缺省密钥时应随机生成并标记。
	devConfig := strings.Replace(validConfigYAML, "env: test", "env: dev", 1)
	devConfig = strings.Replace(devConfig, `jwt_secret: "0123456789abcdef0123456789abcdef"`, `jwt_secret: ""`, 1)
	devPath := writeConfig(t, devConfig)
	cfg, err := LoadConfig([]string{"serve", "-config", devPath})
	if err != nil {
		t.Fatalf("开发环境应允许随机密钥: %v", err)
	}
	if !cfg.SecretGenerated || len(cfg.Auth.JWTSecret) < 32 {
		t.Fatalf("应生成临时密钥: generated=%v len=%d", cfg.SecretGenerated, len(cfg.Auth.JWTSecret))
	}
}

// TestDurationUnmarshal 验证 YAML 时长既支持 "15s"，也支持整数秒。
func TestDurationUnmarshal(t *testing.T) {
	var fromString struct {
		Timeout Duration `yaml:"timeout"`
	}
	if err := yaml.Unmarshal([]byte("timeout: 15s"), &fromString); err != nil {
		t.Fatalf("解析 15s 失败: %v", err)
	}
	if fromString.Timeout.Std() != 15*time.Second {
		t.Fatalf("15s 解析不正确: %v", fromString.Timeout.Std())
	}

	var fromInt struct {
		Timeout Duration `yaml:"timeout"`
	}
	if err := yaml.Unmarshal([]byte("timeout: 90"), &fromInt); err != nil {
		t.Fatalf("解析整数秒失败: %v", err)
	}
	if fromInt.Timeout.Std() != 90*time.Second {
		t.Fatalf("90 秒解析不正确: %v", fromInt.Timeout.Std())
	}

	var invalid struct {
		Timeout Duration `yaml:"timeout"`
	}
	if err := yaml.Unmarshal([]byte("timeout: abc"), &invalid); err == nil {
		t.Fatal("非法时长应返回错误")
	}
}
