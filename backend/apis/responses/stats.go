package responses

import (
	"time"

	"deepbbs/internal/post"
)

// StatsResponse 是论坛聚合统计响应。
type StatsResponse struct {
	// PostCount 是未删除帖子数。
	PostCount int64 `json:"post_count"`
	// UserCount 是注册用户数。
	UserCount int64 `json:"user_count"`
	// ViewCount 是所有帖子阅读数总和。
	ViewCount int64 `json:"view_count"`
	// LatestPostAt 是最新帖子发布时间；没有帖子时为 null。
	LatestPostAt *time.Time `json:"latest_post_at"`
}

// NewStatsResponse 构造统计响应；时间统一转为 UTC。
func NewStatsResponse(stats post.Stats) StatsResponse {
	var latest *time.Time
	if stats.LatestPostAt != nil {
		utc := stats.LatestPostAt.UTC()
		latest = &utc
	}
	return StatsResponse{
		PostCount:    stats.PostCount,
		UserCount:    stats.UserCount,
		ViewCount:    stats.ViewCount,
		LatestPostAt: latest,
	}
}

// HealthResponse 是健康检查响应（不使用统一信封）。
type HealthResponse struct {
	// Status 是 ok 或 degraded。
	Status string `json:"status"`
	// Version 是构建版本号。
	Version string `json:"version"`
	// Commit 是构建提交哈希。
	Commit string `json:"commit"`
	// BuildTime 是构建时间。
	BuildTime string `json:"build_time"`
	// Time 是服务器当前时间（UTC）。
	Time time.Time `json:"time"`
	// UptimeSeconds 是进程已运行秒数。
	UptimeSeconds int64 `json:"uptime_seconds"`
}
