// Package bootstrap 是 DeepBBS 的组合根：负责按顺序启动配置、日志、数据库、
// 业务服务、HTTP 服务与 MCP 服务，并在收到退出信号时逆序关闭。
//
// 设计原则：
//  1. main 只声明设备顺序，不包含任何业务或装配细节；
//  2. 每个设备实现 Start/End，启动失败会回滚已启动的设备；
//  3. 依赖通过 *App 显式传递，不使用全局变量或 init() 装配。
package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/reader"
	"deepbbs/internal/user"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Device 是启动器管理的生命周期单元。
//
// Start 必须快速返回（监听、连接等异步工作放到 goroutine 中），
// End 负责释放资源；End 会收到带超时的 ctx，实现方必须尊重该超时。
type Device interface {
	// Name 返回设备名称，用于启动日志与错误定位。
	Name() string
	// Start 启动设备；返回错误时启动器会回滚已启动的设备。
	Start(ctx context.Context) error
	// End 停止设备并释放资源。
	End(ctx context.Context) error
}

// conditionalDevice 是可选接口：设备可以声明自己在哪些运行模式下生效。
// 例如 HTTP 设备只在 serve 模式启动，stdio MCP 设备只在 mcp 模式启动。
type conditionalDevice interface {
	Applies(app *App) bool
}

// appAware 是可选接口：启动器在 Add 阶段把 *App 注入设备，
// 避免每个设备构造函数都重复传参。
type appAware interface {
	bind(app *App)
}

// App 保存进程级共享依赖，所有设备都通过它读写。
// 字段在对应设备 Start 成功后才有值，其他设备不得提前使用。
type App struct {
	// Config 是加载并校验后的配置，由 ConfigDevice 填充。
	Config *Config
	// Logger 是结构化日志器（输出到 stderr，避免污染 MCP stdio 协议通道）。
	Logger *slog.Logger
	// DB 是 GORM 句柄，由 DatabaseDevice 填充。
	DB *gorm.DB
	// Issuer 负责签发/校验 JWT。
	Issuer *auth.Issuer
	// Users 是用户业务服务。
	Users *user.Service
	// Posts 是帖子业务服务。
	Posts *post.Service
	// ReaderAuth 是阅读端访问密钥认证器。
	ReaderAuth *reader.Auth
	// Router 是 Gin 引擎，由 HTTPDevice 构造。
	Router *gin.Engine
	// Version / Commit / BuildTime 来自构建注入，用于日志与健康检查。
	Version   string
	Commit    string
	BuildTime string
	// StartedAt 是进程启动时间，用于运行时长统计。
	StartedAt time.Time
}

// Boost 是启动器本体。
type Boost struct {
	// app 保存共享依赖。
	app *App
	// devices 是按启动顺序注册的设备列表。
	devices []Device
	// started 记录已成功启动的设备，用于逆序关闭。
	started []Device
	// finished 表示 Run 已经结束（版本命令或启动失败），Waiting 无需等待信号。
	finished bool
	// exitCode 是进程最终退出码，非 0 表示启动失败。
	exitCode int
}

// New 创建启动器，并注入构建信息。
func New(version, commit, buildTime string) *Boost {
	return &Boost{
		app: &App{
			Version:   version,
			Commit:    commit,
			BuildTime: buildTime,
			StartedAt: time.Now(),
		},
	}
}

// Add 按顺序注册设备；后注册的设备先关闭。
func (b *Boost) Add(devices ...Device) *Boost {
	for _, d := range devices {
		if d == nil {
			continue
		}
		if aware, ok := d.(appAware); ok {
			aware.bind(b.app)
		}
		b.devices = append(b.devices, d)
	}
	return b
}

// Run 依次启动设备。
//
// 启动失败时会逆序关闭已启动的设备，保证不留下半启动的进程；
// 版本命令（deepbbs version）在配置加载后直接打印并结束。
func (b *Boost) Run() *Boost {
	for _, d := range b.devices {
		if cond, ok := d.(conditionalDevice); ok && !cond.Applies(b.app) {
			continue
		}
		if err := d.Start(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "启动失败 [%s]: %v\n", d.Name(), err)
			b.exitCode = 1
			b.finished = true
			b.shutdown()
			return b
		}
		b.started = append(b.started, d)

		// 版本命令只需要配置加载完成后即可输出，后续设备（DB/HTTP/MCP）无需启动。
		if b.app.Config != nil && b.app.Config.Command == CommandVersion {
			fmt.Printf("DeepBBS %s (commit %s, built %s)\n", b.app.Version, b.app.Commit, b.app.BuildTime)
			b.finished = true
			b.shutdown()
			return b
		}
	}
	return b
}

// Waiting 阻塞等待 SIGINT/SIGTERM，然后逆序关闭所有设备。
//
// 如果 Run 已经结束（版本命令或启动失败），Waiting 直接按退出码退出。
func (b *Boost) Waiting() {
	if b.finished {
		if b.exitCode != 0 {
			os.Exit(b.exitCode)
		}
		return
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	signal.Stop(sigCh)

	if b.app.Logger != nil {
		b.app.Logger.Info("收到退出信号，开始优雅关闭", "signal", sig.String())
	}
	b.shutdown()
	if b.exitCode != 0 {
		os.Exit(b.exitCode)
	}
}

// shutdown 逆序关闭已启动设备，使用配置中的 shutdown_timeout（默认 10s）。
func (b *Boost) shutdown() {
	timeout := 10 * time.Second
	if b.app.Config != nil && b.app.Config.Server.ShutdownTimeout > 0 {
		timeout = b.app.Config.Server.ShutdownTimeout.Std()
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for i := len(b.started) - 1; i >= 0; i-- {
		d := b.started[i]
		if err := d.End(ctx); err != nil && b.app.Logger != nil {
			b.app.Logger.Error("关闭设备失败", "device", d.Name(), "err", err)
		}
	}
	b.started = nil
}

// App 返回共享依赖，主要供测试与设备实现使用。
func (b *Boost) App() *App {
	return b.app
}
