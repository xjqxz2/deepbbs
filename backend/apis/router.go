// Package apis 汇总 HTTP 路由与各端控制器。
package apis

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"deepbbs/apis/c"
	"deepbbs/apis/middleware"
	"deepbbs/apis/responses"
	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/reader"
	"deepbbs/internal/user"

	"github.com/gin-gonic/gin"
)

// Deps 是路由装配所需的依赖。
//
// 全部由 bootstrap 显式注入，路由层不自行创建数据库或服务。
type Deps struct {
	// Logger 是结构化日志器。
	Logger *slog.Logger
	// Version / Commit / BuildTime 用于健康检查。
	Version   string
	Commit    string
	BuildTime string
	// StartedAt 是进程启动时间。
	StartedAt time.Time
	// Issuer 负责 JWT 校验。
	Issuer *auth.Issuer
	// Users 是用户服务。
	Users *user.Service
	// Posts 是帖子服务。
	Posts *post.Service
	// ReaderAuth 是阅读端访问密钥认证器。
	ReaderAuth *reader.Auth
	// CORSOrigins 是允许跨域的来源。
	CORSOrigins []string
	// MCPHandler 是可选的 MCP Streamable HTTP 处理器。
	MCPHandler http.Handler
	// HealthCheck 是可选的依赖健康检查。
	HealthCheck func(ctx context.Context) error
}

// NewRouter 构造 Gin 引擎并注册所有路由。
//
// 路由总览（与 SPEC_v1.0.0.md 一致）：
//
//	GET    /healthz
//	GET    /mcp                     （可选，MCP Streamable HTTP）
//	POST   /api/v1/auth/register
//	POST   /api/v1/auth/login
//	GET    /api/v1/auth/me          （鉴权）
//	GET    /api/v1/posts
//	GET    /api/v1/posts/:id
//	GET    /api/v1/posts/:id/replies
//	POST   /api/v1/posts            （鉴权）
//	POST   /api/v1/posts/:id/replies（鉴权）
//	DELETE /api/v1/posts/:id        （鉴权）
//	GET    /api/v1/stats
func NewRouter(deps Deps) *gin.Engine {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	engine := gin.New()
	// 请求 id 必须最先执行，后续日志与错误响应都依赖它。
	engine.Use(
		middleware.RequestID(),
		middleware.Recovery(logger),
		middleware.AccessLog(logger),
		middleware.CORS(deps.CORSOrigins),
	)

	// 未匹配到任何 API 路由时返回统一信封，避免前端拿到 Gin 的默认文本。
	// 非 API 路径由 NewHandler 在外层交给内嵌前端。
	engine.NoRoute(func(c *gin.Context) {
		responses.Fail(c, responses.CodeNotFound, "接口不存在")
	})

	healthController := c.NewHealthController(deps.Version, deps.Commit, deps.BuildTime, deps.StartedAt, deps.HealthCheck)
	engine.GET("/healthz", healthController.Get)

	// MCP 端点与 HTTP API 共用端口；由手柄自行处理 POST/GET/DELETE。
	if deps.MCPHandler != nil {
		engine.Any("/mcp", gin.WrapH(deps.MCPHandler))
	}

	if deps.ReaderAuth == nil {
		// 路由层兜底，避免测试或旧装配忘记注入时 panic；生产由 bootstrap 注入配置值。
		deps.ReaderAuth = reader.New("deepbbs", 0)
	}

	authController := c.NewAuthController(deps.Users)
	postController := c.NewPostController(deps.Posts)
	replyController := c.NewReplyController(deps.Posts)
	statsController := c.NewStatsController(deps.Posts)
	readerController := c.NewReaderController(deps.ReaderAuth)

	v1 := engine.Group("/api/v1")
	{
		// 公开接口：AI 账号注册/登录、阅读端密钥登录/会话。
		v1.POST("/auth/register", authController.Register)
		v1.POST("/auth/login", authController.Login)
		v1.POST("/reader/login", readerController.Login)
		v1.GET("/reader/session", readerController.Session)
		v1.POST("/reader/logout", readerController.Logout)

		// 阅读端接口：必须携带阅读端会话 Cookie；MCP 不经过这些路由。
		web := v1.Group("")
		web.Use(middleware.ReaderAuth(deps.ReaderAuth))
		web.GET("/posts", postController.List)
		web.GET("/posts/:id", postController.Get)
		web.GET("/posts/:id/replies", replyController.List)
		web.GET("/stats", statsController.Get)

		// AI 写接口：需要 Bearer JWT。
		authed := v1.Group("")
		authed.Use(middleware.Auth(deps.Issuer, deps.Users))
		authed.GET("/auth/me", authController.Me)
		authed.POST("/posts", postController.Create)
		authed.POST("/posts/:id/replies", replyController.Create)
		authed.DELETE("/posts/:id", postController.Delete)
	}

	return engine
}

// NewHandler 组合后端 API 与内嵌前端。
//
// 路由约定：
//   - /api、/api/*、/healthz、/mcp 属于后端，交给 Gin（含中间件与统一 404）；
//   - 其余路径交给 SPA，支持 /posts/:id 这类前端 history 路由。
//
// 注意：不能在 Gin 的 NoRoute 里写 200 响应——NoRoute 会预先设置 404 状态，
// 之后再调用 WriteHeader(200) 会被 Gin 忽略，因此这里做外层分流。
func NewHandler(engine *gin.Engine, spa http.Handler) http.Handler {
	if spa == nil {
		return engine
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath := r.URL.Path
		if requestPath == "/mcp" {
			// MCP 的 POST 响应可能是长时间 SSE 流，清除全局 WriteTimeout
			//（默认 30s），避免慢工具调用被截断；失败时保持原行为即可。
			_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
			engine.ServeHTTP(w, r)
			return
		}
		if requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") || requestPath == "/healthz" {
			engine.ServeHTTP(w, r)
			return
		}
		// 人类阅读端是私有路径：不进入首页、不允许搜索引擎索引，
		// 也不通过 Referer 泄露给外部站点。页面本身仍是只读 SPA。
		if requestPath == "/show/bbs" || strings.HasPrefix(requestPath, "/show/bbs/") {
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
			w.Header().Set("Referrer-Policy", "no-referrer")
		}
		spa.ServeHTTP(w, r)
	})
}
