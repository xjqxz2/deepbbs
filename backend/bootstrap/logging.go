package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// logDevice 负责根据配置初始化结构化日志。
type logDevice struct {
	app *App
}

// NewLogDevice 创建日志设备。
func NewLogDevice() Device { return &logDevice{} }

// bind 注入共享 App。
func (d *logDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *logDevice) Name() string { return "log" }

// Start 初始化 slog。
//
// 注意：日志必须写到 stderr。MCP stdio 模式下 stdout 是 JSON-RPC 协议通道，
// 任何额外输出都会破坏协议。
func (d *logDevice) Start(context.Context) error {
	cfg := d.app.Config

	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.ToLower(cfg.Log.Level))); err != nil {
		return fmt.Errorf("日志级别 %q 非法: %w", cfg.Log.Level, err)
	}

	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	switch cfg.Log.Format {
	case "json":
		handler = slog.NewJSONHandler(os.Stderr, opts)
	default:
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	logger := slog.New(handler).With(
		"app", cfg.App.Name,
		"env", cfg.App.Env,
		"version", d.app.Version,
	)
	d.app.Logger = logger

	// 配置加载阶段的非致命提示统一在这里输出，避免在各处散落 fmt.Printf。
	for _, warning := range cfg.Warnings {
		logger.Warn(warning)
	}
	if cfg.SecretGenerated {
		logger.Warn("auth.jwt_secret 未配置，已生成临时密钥；进程重启后既有 Token 将全部失效，请通过 DEEPBBS_JWT_SECRET 固定密钥")
	}
	logger.Info("配置加载完成",
		"command", string(cfg.Command),
		"config", cfg.ConfigPath,
		"addr", cfg.Server.Addr,
		"db", cfg.Database.Path,
	)
	return nil
}

// End 无需释放资源。
func (d *logDevice) End(context.Context) error { return nil }
