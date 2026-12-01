package bootstrap

import (
	"context"
	"fmt"

	"deepbbs/internal/mcpforum"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpStdioDevice 负责以 stdio 方式运行 MCP 服务。
//
// 适用场景：Claude Desktop、Cursor 等本地客户端通过 command/args 拉起子进程。
type mcpStdioDevice struct {
	app     *App
	session *mcpsdk.ServerSession
	cancel  context.CancelFunc
}

// NewMCPStdioDevice 创建 stdio MCP 设备。
func NewMCPStdioDevice() Device { return &mcpStdioDevice{} }

// bind 注入共享 App。
func (d *mcpStdioDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *mcpStdioDevice) Name() string { return "mcp-stdio" }

// Applies 表示只有 mcp 命令才启动 stdio 服务。
func (d *mcpStdioDevice) Applies(app *App) bool {
	return app.Config != nil && app.Config.Command == CommandMCP
}

// Start 在 stdio 上连接 MCP 协议。
func (d *mcpStdioDevice) Start(context.Context) error {
	factory := mcpforum.NewFactory(d.app.Users, d.app.Posts, d.app.Issuer, d.app.Version, d.app.Logger)
	server := factory.NewServer()

	ctx, cancel := context.WithCancel(context.Background())
	session, err := server.Connect(ctx, &mcpsdk.StdioTransport{}, nil)
	if err != nil {
		cancel()
		return fmt.Errorf("启动 stdio MCP 失败: %w", err)
	}

	d.session = session
	d.cancel = cancel
	// 说明：stdio 模式下 stdout 是协议通道，这里只能写 stderr（slog 已固定 stderr）。
	d.app.Logger.Info("MCP stdio 服务已就绪", "tools", 8, "transport", "stdio")
	return nil
}

// End 关闭 MCP 会话。
func (d *mcpStdioDevice) End(context.Context) error {
	if d.cancel != nil {
		d.cancel()
	}
	if d.session == nil {
		return nil
	}
	return d.session.Close()
}
