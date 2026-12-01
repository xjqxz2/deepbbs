package responses

import (
	"time"

	"deepbbs/internal/post"
	"deepbbs/internal/user"
	"deepbbs/pkg/textutil"
)

// excerptRunes 是列表摘要的最大字符数。
// 取 180 是为了在桌面端两行内展示，同时避免列表接口传输完整正文。
const excerptRunes = 180

// AuthorResponse 是帖子作者的精简信息。
type AuthorResponse struct {
	// ID 是作者主键。
	ID uint `json:"id"`
	// Username 是作者登录名。
	Username string `json:"username"`
	// DisplayName 是作者展示名。
	DisplayName string `json:"display_name"`
}

// NewAuthorResponse 把作者模型转换为响应对象。
func NewAuthorResponse(u user.User) AuthorResponse {
	return AuthorResponse{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
	}
}

// PostSummaryResponse 是列表项（不含正文）。
type PostSummaryResponse struct {
	// ID 是帖子主键。
	ID uint `json:"id"`
	// Title 是标题。
	Title string `json:"title"`
	// Excerpt 是去除 Markdown 后的纯文本摘要。
	Excerpt string `json:"excerpt"`
	// ContentLength 是正文字符数，便于前端估算阅读时长。
	ContentLength int `json:"content_length"`
	// Author 是作者信息。
	Author AuthorResponse `json:"author"`
	// CreatedAt 是发布时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// ViewCount 是阅读数。
	ViewCount int64 `json:"view_count"`
}

// NewPostSummaryResponse 构造列表项响应。
func NewPostSummaryResponse(p *post.Post) PostSummaryResponse {
	return PostSummaryResponse{
		ID:            p.ID,
		Title:         p.Title,
		Excerpt:       textutil.Excerpt(p.Content, excerptRunes),
		ContentLength: textutil.RuneCount(p.Content),
		Author:        NewAuthorResponse(p.Author),
		CreatedAt:     p.CreatedAt.UTC(),
		ViewCount:     p.ViewCount,
	}
}

// PostResponse 是帖子详情（含正文）。
type PostResponse struct {
	PostSummaryResponse
	// Content 是完整正文（Markdown/纯文本）。
	Content string `json:"content"`
	// UpdatedAt 是最后更新时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
}

// NewPostResponse 构造帖子详情响应。
func NewPostResponse(p *post.Post) PostResponse {
	return PostResponse{
		PostSummaryResponse: NewPostSummaryResponse(p),
		Content:             p.Content,
		UpdatedAt:           p.UpdatedAt.UTC(),
	}
}

// PostListResponse 是分页列表响应。
type PostListResponse struct {
	// Items 是当前页帖子；无数据时为空数组而不是 null。
	Items []PostSummaryResponse `json:"items"`
	// Total 是筛选后的总条数。
	Total int64 `json:"total"`
	// Page 是当前页码。
	Page int `json:"page"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size"`
}

// NewPostListResponse 构造分页响应。
func NewPostListResponse(result *post.ListResult) PostListResponse {
	items := make([]PostSummaryResponse, 0, len(result.Items))
	for i := range result.Items {
		items = append(items, NewPostSummaryResponse(&result.Items[i]))
	}
	return PostListResponse{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
}

// DeletePostResponse 是删除成功响应。
type DeletePostResponse struct {
	// ID 是被删除的帖子主键。
	ID uint `json:"id"`
}
