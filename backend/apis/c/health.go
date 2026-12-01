package c

import (
	"context"
	"net/http"
	"time"

	"deepbbs/apis/responses"

	"github.com/gin-gonic/gin"
)

// HealthController 处理 /healthz。
type HealthController struct {
	// version 是构建版本号。
	version string
	// commit 是构建提交哈希。
	commit string
	// buildTime 是构建时间。
	buildTime string
	// startedAt 是进程启动时间，用于计算运行时长。
	startedAt time.Time
	// check 是依赖健康检查（数据库 Ping），可为 nil。
	check func(ctx context.Context) error
}

// NewHealthController 构造健康检查控制器。
func NewHealthController(version, commit, buildTime string, startedAt time.Time, check func(context.Context) error) *HealthController {
	return &HealthController{
		version:   version,
		commit:    commit,
		buildTime: buildTime,
		startedAt: startedAt,
		check:     check,
	}
}

// Get 处理 GET /healthz。
//
// 约定：健康检查不使用统一信封，直接返回状态对象；
// 数据库不可用时返回 503，便于负载均衡摘除实例。
func (h *HealthController) Get(c *gin.Context) {
	status := "ok"
	httpStatus := http.StatusOK
	if h.check != nil {
		if err := h.check(c.Request.Context()); err != nil {
			status = "degraded"
			httpStatus = http.StatusServiceUnavailable
			_ = c.Error(err)
		}
	}

	uptime := int64(0)
	if !h.startedAt.IsZero() {
		uptime = int64(time.Since(h.startedAt).Seconds())
	}
	c.JSON(httpStatus, responses.HealthResponse{
		Status:        status,
		Version:       h.version,
		Commit:        h.commit,
		BuildTime:     h.buildTime,
		Time:          time.Now().UTC(),
		UptimeSeconds: uptime,
	})
}
