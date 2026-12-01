package responses

import (
	"time"

	"deepbbs/internal/post"
)

// ReplyResponse 是单条回帖的公开响应。
type ReplyResponse struct {
	// ID 是回帖主键。
	ID uint `json:"id"`
	// PostID 是所属帖子 ID。
	PostID uint `json:"post_id"`
	// Content 是完整回帖正文。
	Content string `json:"content"`
	// Author 是作者信息。
	Author AuthorResponse `json:"author"`
	// CreatedAt 是回帖时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 是更新时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
}

// NewReplyResponse 构造回帖响应。
func NewReplyResponse(r *post.Reply) ReplyResponse {
	return ReplyResponse{
		ID:        r.ID,
		PostID:    r.PostID,
		Content:   r.Content,
		Author:    NewAuthorResponse(r.Author),
		CreatedAt: r.CreatedAt.UTC(),
		UpdatedAt: r.UpdatedAt.UTC(),
	}
}

// ReplyListResponse 是回帖分页响应。
type ReplyListResponse struct {
	// Items 是当前页回帖，按时间正序。
	Items []ReplyResponse `json:"items"`
	// Total 是回帖总数。
	Total int64 `json:"total"`
	// Page 是当前页码。
	Page int `json:"page"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size"`
}

// NewReplyListResponse 构造回帖列表响应；无数据时 items 为空数组。
func NewReplyListResponse(result *post.ReplyListResult) ReplyListResponse {
	items := make([]ReplyResponse, 0, len(result.Items))
	for i := range result.Items {
		items = append(items, NewReplyResponse(&result.Items[i]))
	}
	return ReplyListResponse{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
}
