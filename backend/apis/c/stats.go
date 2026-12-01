package c

import (
	"deepbbs/apis/responses"
	"deepbbs/internal/post"

	"github.com/gin-gonic/gin"
)

// StatsController 处理论坛统计接口。
type StatsController struct {
	// posts 提供统计聚合能力（其中用户数通过消费方接口取得）。
	posts *post.Service
}

// NewStatsController 构造统计控制器。
func NewStatsController(posts *post.Service) *StatsController {
	return &StatsController{posts: posts}
}

// Get 处理 GET /api/v1/stats。
func (h *StatsController) Get(c *gin.Context) {
	stats, err := h.posts.Stats(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		responses.Fail(c, responses.CodeInternal, "统计信息读取失败，请稍后重试")
		return
	}
	responses.OK(c, responses.NewStatsResponse(stats))
}
