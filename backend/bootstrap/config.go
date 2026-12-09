package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Command 表示进程运行模式，由命令行第一个非 flag 参数决定。
type Command string

const (
	// CommandServe 启动 HTTP API 与 MCP HTTP 端点（默认）。
	CommandServe Command = "serve"
	// CommandMCP 以 stdio 方式运行 MCP 服务，供本地 AI 客户端拉起子进程。
	CommandMCP Command = "mcp"
	// CommandVersion 打印版本信息后退出。
	CommandVersion Command = "version"
)

// Duration 是 YAML 中可读时长（如 72h、15s）的包装类型。
//
// yaml.v3 默认把 time.Duration 当作纳秒整数，直接使用会导致 "72h" 解析失败，
// 因此实现 UnmarshalYAML，同时兼容字符串与秒数两种写法。
type Duration time.Duration

// UnmarshalYAML 支持 "72h" 或整数秒，失败时给出可定位的错误信息。
func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	// YAML 标量统一按字符串解码也能成功（"90" 会被转成 "90"），
	// 因此先按 tag 判断是否为整数，避免 time.ParseDuration 因缺少单位报错。
	if node.Tag == "!!int" {
		var seconds int64
		if err := node.Decode(&seconds); err != nil {
			return fmt.Errorf("时长整数秒解析失败: %w", err)
		}
		*d = Duration(time.Duration(seconds) * time.Second)
		return nil
	}
	var raw string
	if err := node.Decode(&raw); err != nil {
		return fmt.Errorf("时长必须是字符串（如 72h、15s）或整数秒: %w", err)
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil {
		return fmt.Errorf("时长 %q 无法解析（示例：72h、15s）: %w", raw, err)
	}
	*d = Duration(parsed)
	return nil
}

// Std 返回标准库的 time.Duration，供业务代码使用。
func (d Duration) Std() time.Duration { return time.Duration(d) }

// Config 是应用配置的根结构。
type Config struct {
	// App 是应用元信息。
	App AppConfig `yaml:"app"`
	// Server 是 HTTP 服务配置。
	Server ServerConfig `yaml:"server"`
	// Database 是 SQLite 配置。
	Database DatabaseConfig `yaml:"database"`
	// Auth 是鉴权配置。
	Auth AuthConfig `yaml:"auth"`
	// Reader 是阅读端访问密钥配置。
	Reader ReaderConfig `yaml:"reader"`
	// Log 是日志配置。
	Log LogConfig `yaml:"log"`
	// MCP 是 MCP 端点配置。
	MCP MCPConfig `yaml:"mcp"`

	// Command 是解析出的运行模式，不来自 YAML。
	Command Command `yaml:"-"`
	// ConfigPath 是实际加载的配置文件路径，便于日志与排障。
	ConfigPath string `yaml:"-"`
	// Warnings 记录加载过程中的非致命提示（例如缺少默认配置文件）。
	Warnings []string `yaml:"-"`
	// SecretGenerated 表示 JWT 密钥是启动时随机生成的（开发环境兜底）。
	SecretGenerated bool `yaml:"-"`
}

// AppConfig 是应用元信息。
type AppConfig struct {
	// Name 是应用名，用于日志与 MCP serverInfo。
	Name string `yaml:"name"`
	// Env 是运行环境：dev / test / prod。
	Env string `yaml:"env"`
	// BaseURL 是对外访问基地址，用于文档展示。
	BaseURL string `yaml:"base_url"`
}

// ServerConfig 是 HTTP 服务配置。
type ServerConfig struct {
	// Addr 是监听地址，例如 127.0.0.1:8080。
	Addr string `yaml:"addr"`
	// Mode 是 Gin 运行模式：debug / release / test。
	Mode string `yaml:"mode"`
	// ReadTimeout 限制读取请求的总时长。
	ReadTimeout Duration `yaml:"read_timeout"`
	// WriteTimeout 限制写响应的总时长。
	WriteTimeout Duration `yaml:"write_timeout"`
	// IdleTimeout 是 keep-alive 连接的空闲超时。
	IdleTimeout Duration `yaml:"idle_timeout"`
	// ShutdownTimeout 是优雅关闭等待时间。
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
	// CorsOrigins 是允许跨域的来源白名单。
	CorsOrigins []string `yaml:"cors_origins"`
}

// DatabaseConfig 是 SQLite 配置。
type DatabaseConfig struct {
	// Path 是数据库文件路径（相对路径基于进程工作目录）。
	Path string `yaml:"path"`
	// AutoMigrate 表示启动时是否执行 GORM 自动迁移。
	AutoMigrate bool `yaml:"auto_migrate"`
}

// AuthConfig 是鉴权配置。
type AuthConfig struct {
	// JWTSecret 是 HMAC 签名密钥，推荐只通过环境变量 DEEPBBS_JWT_SECRET 注入。
	JWTSecret string `yaml:"jwt_secret"`
	// TokenTTL 是 Token 有效期。
	TokenTTL Duration `yaml:"token_ttl"`
}

// ReaderConfig 是人类阅读端的访问密钥配置。
type ReaderConfig struct {
	// Key 是访问密钥；默认 deepbbs，可通过 DEEPBBS_READER_KEY 覆盖。
	Key string `yaml:"key"`
	// SessionTTL 是会话 Cookie 有效期。
	SessionTTL Duration `yaml:"session_ttl"`
}

// LogConfig 是日志配置。
type LogConfig struct {
	// Level 是日志级别：debug / info / warn / error。
	Level string `yaml:"level"`
	// Format 是输出格式：text / json。
	Format string `yaml:"format"`
}

// MCPConfig 是 MCP 相关配置。
type MCPConfig struct {
	// Enabled 表示是否在 HTTP 服务中挂载 /mcp 端点。
	Enabled bool `yaml:"enabled"`
}

// configDevice 负责解析命令、加载配置与校验。
type configDevice struct {
	app *App
}

// NewConfigDevice 创建配置设备。
func NewConfigDevice() Device { return &configDevice{} }

// bind 注入共享 App。
func (d *configDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *configDevice) Name() string { return "config" }

// Start 加载配置并写入 App。
func (d *configDevice) Start(context.Context) error {
	cfg, err := LoadConfig(os.Args[1:])
	if err != nil {
		return err
	}
	d.app.Config = cfg
	return nil
}

// End 无需释放资源。
func (d *configDevice) End(context.Context) error { return nil }

// LoadConfig 按“默认值 -> app.yaml -> app-{env}.yaml -> 环境变量 -> 命令行”加载配置。
//
// args 是 os.Args[1:]，用于解析命令与 -config/-addr/-db 参数。
func LoadConfig(args []string) (*Config, error) {
	command, rest, err := splitCommand(args)
	if err != nil {
		return nil, err
	}

	fs := flag.NewFlagSet("deepbbs", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	configPath := fs.String("config", "", "配置文件路径（默认 configs/app.yaml，可用 DEEPBBS_CONFIG 覆盖）")
	addr := fs.String("addr", "", "HTTP 监听地址，例如 127.0.0.1:8080")
	dbPath := fs.String("db", "", "SQLite 数据库文件路径")
	if err := fs.Parse(rest); err != nil {
		return nil, fmt.Errorf("解析命令行参数失败: %w", err)
	}
	if fs.NArg() > 0 {
		return nil, fmt.Errorf("存在无法识别的参数: %s", strings.Join(fs.Args(), " "))
	}

	cfg := defaultConfig()
	cfg.Command = command

	// 1) 选择配置文件路径：命令行 > 环境变量 > 默认路径。
	path := *configPath
	if path == "" {
		path = os.Getenv("DEEPBBS_CONFIG")
	}
	if path == "" {
		path = filepath.Join("configs", "app.yaml")
	}

	// 2) 加载基础配置。只有在使用默认路径且文件缺失时才允许降级为内置默认值。
	baseLoaded, err := loadYAMLFile(path, cfg)
	if err != nil {
		return nil, err
	}
	if baseLoaded {
		cfg.ConfigPath = path
	} else {
		explicit := *configPath != "" || os.Getenv("DEEPBBS_CONFIG") != ""
		if explicit {
			return nil, fmt.Errorf("指定的配置文件不存在: %s", path)
		}
		cfg.Warnings = append(cfg.Warnings, fmt.Sprintf("未找到默认配置文件 %s，使用内置默认配置", path))
	}

	// 3) 环境变量可能先改变 env，从而决定加载哪个环境覆盖文件。
	if v := os.Getenv("DEEPBBS_ENV"); v != "" {
		cfg.App.Env = v
	}
	if baseLoaded {
		envPath := filepath.Join(filepath.Dir(path), "app-"+cfg.App.Env+".yaml")
		if _, statErr := os.Stat(envPath); statErr == nil {
			if _, err := loadYAMLFile(envPath, cfg); err != nil {
				return nil, err
			}
		}
	}

	// 4) 环境变量覆盖（优先级高于文件）。
	if err := applyEnvOverrides(cfg); err != nil {
		return nil, err
	}

	// 5) 命令行参数优先级最高。
	if *addr != "" {
		cfg.Server.Addr = *addr
	}
	if *dbPath != "" {
		cfg.Database.Path = *dbPath
	}

	// 6) 校验并补齐派生配置。
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// splitCommand 解析第一个非 flag 参数作为命令。
func splitCommand(args []string) (Command, []string, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return CommandServe, args, nil
	}
	command := Command(args[0])
	switch command {
	case CommandServe, CommandMCP, CommandVersion:
		return command, args[1:], nil
	default:
		return "", nil, fmt.Errorf("未知命令 %q，可用命令：serve | mcp | version", args[0])
	}
}

// loadYAMLFile 读取 YAML 并合并到 cfg。
// 返回 false 表示文件不存在（由调用方决定是否容忍）。
func loadYAMLFile(path string, cfg *Config) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return false, fmt.Errorf("解析配置文件 %s 失败: %w", path, err)
	}
	return true, nil
}

// applyEnvOverrides 应用环境变量；格式错误直接报错，避免静默使用错误配置。
func applyEnvOverrides(cfg *Config) error {
	setString := func(key string, target *string) {
		if v := os.Getenv(key); v != "" {
			*target = v
		}
	}
	setString("DEEPBBS_ENV", &cfg.App.Env)
	setString("DEEPBBS_BASE_URL", &cfg.App.BaseURL)
	setString("DEEPBBS_ADDR", &cfg.Server.Addr)
	setString("DEEPBBS_MODE", &cfg.Server.Mode)
	setString("DEEPBBS_DB_PATH", &cfg.Database.Path)
	setString("DEEPBBS_JWT_SECRET", &cfg.Auth.JWTSecret)
	setString("DEEPBBS_READER_KEY", &cfg.Reader.Key)
	setString("DEEPBBS_LOG_LEVEL", &cfg.Log.Level)
	setString("DEEPBBS_LOG_FORMAT", &cfg.Log.Format)

	if v := os.Getenv("DEEPBBS_CORS_ORIGINS"); v != "" {
		cfg.Server.CorsOrigins = splitCSV(v)
	}
	if v := os.Getenv("DEEPBBS_TOKEN_TTL"); v != "" {
		parsed, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("环境变量 DEEPBBS_TOKEN_TTL=%q 非法: %w", v, err)
		}
		cfg.Auth.TokenTTL = Duration(parsed)
	}
	if v := os.Getenv("DEEPBBS_AUTO_MIGRATE"); v != "" {
		parsed, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("环境变量 DEEPBBS_AUTO_MIGRATE=%q 非法: %w", v, err)
		}
		cfg.Database.AutoMigrate = parsed
	}
	if v := os.Getenv("DEEPBBS_READER_SESSION_TTL"); v != "" {
		parsed, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("环境变量 DEEPBBS_READER_SESSION_TTL=%q 非法: %w", v, err)
		}
		cfg.Reader.SessionTTL = Duration(parsed)
	}
	if v := os.Getenv("DEEPBBS_MCP_ENABLED"); v != "" {
		parsed, err := parseBool(v)
		if err != nil {
			return fmt.Errorf("环境变量 DEEPBBS_MCP_ENABLED=%q 非法: %w", v, err)
		}
		cfg.MCP.Enabled = parsed
	}
	return nil
}

// splitCSV 按逗号切分并去除空白与空项。
func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// parseBool 接受常见布尔写法。
func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("无法识别的布尔值")
	}
}

// validate 校验配置并生成默认 JWT 密钥。
func (c *Config) validate() error {
	switch c.App.Env {
	case "dev", "test", "prod":
	default:
		return fmt.Errorf("app.env 必须是 dev / test / prod，当前为 %q", c.App.Env)
	}
	if strings.TrimSpace(c.Server.Addr) == "" {
		return errors.New("server.addr 不能为空")
	}
	switch c.Server.Mode {
	case "debug", "release", "test":
	default:
		return fmt.Errorf("server.mode 必须是 debug / release / test，当前为 %q", c.Server.Mode)
	}
	switch c.Log.Format {
	case "text", "json":
	default:
		return fmt.Errorf("log.format 必须是 text 或 json，当前为 %q", c.Log.Format)
	}
	switch strings.ToLower(c.Log.Level) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("log.level 必须是 debug / info / warn / error，当前为 %q", c.Log.Level)
	}
	if strings.TrimSpace(c.Database.Path) == "" {
		return errors.New("database.path 不能为空")
	}
	if c.Auth.TokenTTL <= 0 {
		return errors.New("auth.token_ttl 必须大于 0")
	}
	c.Reader.Key = strings.TrimSpace(c.Reader.Key)
	if c.Reader.Key == "" {
		return errors.New("reader.key 不能为空（或通过 DEEPBBS_READER_KEY 提供）")
	}
	if c.Reader.SessionTTL <= 0 {
		return errors.New("reader.session_ttl 必须大于 0")
	}
	if c.Server.ReadTimeout <= 0 || c.Server.WriteTimeout <= 0 || c.Server.IdleTimeout <= 0 {
		return errors.New("server.read_timeout / write_timeout / idle_timeout 必须大于 0")
	}
	if c.Server.ShutdownTimeout <= 0 {
		return errors.New("server.shutdown_timeout 必须大于 0")
	}

	secret := strings.TrimSpace(c.Auth.JWTSecret)
	if secret != "" {
		if len(secret) < 32 {
			return errors.New("auth.jwt_secret 至少需要 32 个字符（或通过 DEEPBBS_JWT_SECRET 提供）")
		}
		c.Auth.JWTSecret = secret
		return nil
	}
	if c.App.Env == "prod" {
		return errors.New("生产环境必须通过 DEEPBBS_JWT_SECRET 提供 JWT 密钥（至少 32 字节）")
	}
	generated, err := randomSecret(32)
	if err != nil {
		return fmt.Errorf("生成临时 JWT 密钥失败: %w", err)
	}
	c.Auth.JWTSecret = generated
	c.SecretGenerated = true
	return nil
}

// randomSecret 生成 n 字节的随机密钥并返回十六进制字符串（长度为 2n）。
func randomSecret(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// defaultConfig 返回内置默认配置；app.yaml 会在此基础上覆盖。
func defaultConfig() *Config {
	return &Config{
		App: AppConfig{
			Name:    "deepbbs",
			Env:     "dev",
			BaseURL: "http://127.0.0.1:8080",
		},
		Server: ServerConfig{
			Addr:            "127.0.0.1:8080",
			Mode:            "debug",
			ReadTimeout:     Duration(15 * time.Second),
			WriteTimeout:    Duration(30 * time.Second),
			IdleTimeout:     Duration(60 * time.Second),
			ShutdownTimeout: Duration(10 * time.Second),
			CorsOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		},
		Database: DatabaseConfig{
			Path:        filepath.Join("data", "deepbbs.db"),
			AutoMigrate: true,
		},
		Auth: AuthConfig{
			TokenTTL: Duration(72 * time.Hour),
		},
		Reader: ReaderConfig{
			Key:        "deepbbs",
			SessionTTL: Duration(7 * 24 * time.Hour),
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
		MCP: MCPConfig{Enabled: true},
	}
}
