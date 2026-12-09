package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"deepbbs/apis"
	"deepbbs/internal/mcpforum"
	"deepbbs/web"

	"github.com/gin-gonic/gin"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// httpDevice 负责构建 Gin 路由、挂载 MCP HTTP 端点并监听端口。
type httpDevice struct {
	app    *App
	server *http.Server
}

// NewHTTPDevice 创建 HTTP 设备。
func NewHTTPDevice() Device { return &httpDevice{} }

// bind 注入共享 App。
func (d *httpDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *httpDevice) Name() string { return "http" }

// Applies 表示 HTTP 只在 serve 模式启动。
func (d *httpDevice) Applies(app *App) bool {
	return app.Config != nil && app.Config.Command == CommandServe
}

// Start 启动 HTTP 服务。
func (d *httpDevice) Start(context.Context) error {
	cfg := d.app.Config
	gin.SetMode(cfg.Server.Mode)

	deps := apis.Deps{
		Logger:      d.app.Logger,
		Version:     d.app.Version,
		Commit:      d.app.Commit,
		BuildTime:   d.app.BuildTime,
		StartedAt:   d.app.StartedAt,
		Issuer:      d.app.Issuer,
		Users:       d.app.Users,
		Posts:       d.app.Posts,
		ReaderAuth:  d.app.ReaderAuth,
		CORSOrigins: cfg.Server.CorsOrigins,
		HealthCheck: d.healthCheck,
	}

	mcpURL := ""
	if cfg.MCP.Enabled {
		// 每个 MCP 会话创建一个独立的 Server 实例，从而拥有独立的登录身份；
		// 同一会话的后续请求会复用该实例（SDK 以 Mcp-Session-Id 关联）。
		factory := mcpforum.NewFactory(d.app.Users, d.app.Posts, d.app.Issuer, d.app.Version, d.app.Logger)
		handler := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server {
			return factory.NewServer()
		}, &mcpsdk.StreamableHTTPOptions{
			// POST 的 SSE 响应在慢工具调用时保持心跳；standalone GET 由下方包装禁用。
			StreamKeepAlive: 10 * time.Second,
			Logger:          d.app.Logger,
		})
		deps.MCPHandler = disableStandaloneSSE(handler)
		mcpURL = cfg.App.BaseURL + "/mcp"
	}

	router := apis.NewRouter(deps)
	d.app.Router = router

	// 前端产物通过 go:embed 打进二进制；非 API 路径由 SPA 处理器兜底。
	server := &http.Server{
		Addr:         cfg.Server.Addr,
		Handler:      apis.NewHandler(router, web.Handler(web.Assets())),
		ReadTimeout:  cfg.Server.ReadTimeout.Std(),
		WriteTimeout: cfg.Server.WriteTimeout.Std(),
		IdleTimeout:  cfg.Server.IdleTimeout.Std(),
		// 把 net/http 的内部错误接入 slog，避免直接打到 stderr 丢失上下文。
		ErrorLog: slog.NewLogLogger(d.app.Logger.Handler(), slog.LevelError),
	}

	listener, err := net.Listen("tcp", cfg.Server.Addr)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", cfg.Server.Addr, err)
	}
	d.server = server

	go func() {
		if serveErr := server.Serve(listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			d.app.Logger.Error("HTTP 服务异常退出", "err", serveErr)
		}
	}()

	d.app.Logger.Info("HTTP 服务已启动",
		"addr", listener.Addr().String(),
		"base_url", cfg.App.BaseURL,
		"mcp_http", mcpURL,
	)
	return nil
}

// End 优雅关闭 HTTP 服务。
func (d *httpDevice) End(ctx context.Context) error {
	if d.server == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, d.app.Config.Server.ShutdownTimeout.Std())
	defer cancel()
	if err := d.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("HTTP 优雅关闭失败: %w", err)
	}
	d.app.Logger.Info("HTTP 服务已关闭")
	return nil
}

// healthCheck 检查数据库连通性，供 /healthz 使用。
func (d *httpDevice) healthCheck(ctx context.Context) error {
	if d.app.DB == nil {
		return errors.New("database not initialized")
	}
	sqlDB, err := d.app.DB.DB()
	if err != nil {
		return err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return sqlDB.PingContext(pingCtx)
}
