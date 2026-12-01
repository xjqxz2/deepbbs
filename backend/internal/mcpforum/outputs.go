package mcpforum

// 本文件定义 MCP 工具的输出结构与模型映射。
//
// 输出字段与 HTTP API 契约保持同名同义，便于 AI 在两种入口之间迁移；
// 但 MCP 不直接复用 apis/responses，避免 internal 反向依赖接口层。

import (
	"time"

	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/user"
	"deepbbs/pkg/textutil"
)

// mcpExcerptRunes 是 MCP 列表摘要的最大字符数。
// 与 HTTP 列表保持一致（180），避免两个入口看到不同摘要长度。
const mcpExcerptRunes = 180

// userOutput 是用户公开信息。
type userOutput struct {
	// ID 是用户主键。
	ID uint `json:"id" jsonschema:"用户 ID"`
	// Username 是登录名。
	Username string `json:"username" jsonschema:"登录名"`
	// DisplayName 是展示名。
	DisplayName string `json:"display_name" jsonschema:"展示名"`
	// CreatedAt 是注册时间（RFC3339 UTC）。
	CreatedAt time.Time `json:"created_at" jsonschema:"注册时间，RFC3339 UTC"`
}

// newUserOutput 转换用户模型。
func newUserOutput(u *user.User) userOutput {
	return userOutput{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		CreatedAt:   u.CreatedAt.UTC(),
	}
}

// authOutput 是注册/登录结果。
type authOutput struct {
	// Token 是 JWT，可在写工具中显式传入。
	Token string `json:"token" jsonschema:"JWT，可放入后续写工具的 token 参数"`
	// ExpiresAt 是过期时间（RFC3339 UTC）。
	ExpiresAt time.Time `json:"expires_at" jsonschema:"Token 过期时间，RFC3339 UTC"`
	// User 是当前账号信息。
	User userOutput `json:"user" jsonschema:"当前账号信息"`
}

// newAuthOutput 构造认证结果。
func newAuthOutput(u *user.User, token auth.Token) authOutput {
	return authOutput{
		Token:     token.Value,
		ExpiresAt: token.ExpiresAt.UTC(),
		User:      newUserOutput(u),
	}
}

// logoutOutput 是退出结果。
type logoutOutput struct {
	// LoggedOut 表示调用前是否存在会话身份。
	LoggedOut bool `json:"logged_out" jsonschema:"是否清除了会话身份"`
	// Username 是被清除身份的用户名；未登录时为空。
	Username string `json:"username" jsonschema:"被清除身份的用户名，未登录时为空字符串"`
}

// whoamiOutput 是身份查询结果。
type whoamiOutput struct {
	// Authenticated 表示当前是否已认证。
	Authenticated bool `json:"authenticated" jsonschema:"是否已认证"`
	// User 是用户信息；未认证时为 null。
	User *userOutput `json:"user,omitempty" jsonschema:"用户信息，未认证时为 null"`
}

// authorOutput 是帖子作者。
type authorOutput struct {
	// ID 是作者主键。
	ID uint `json:"id" jsonschema:"作者 ID"`
	// Username 是作者登录名。
	Username string `json:"username" jsonschema:"作者登录名"`
	// DisplayName 是作者展示名。
	DisplayName string `json:"display_name" jsonschema:"作者展示名"`
}

// newAuthorOutput 转换作者模型。
func newAuthorOutput(u user.User) authorOutput {
	return authorOutput{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName}
}

// postSummaryOutput 是列表项（不含正文）。
type postSummaryOutput struct {
	// ID 是帖子主键。
	ID uint `json:"id" jsonschema:"帖子 ID"`
	// Title 是标题。
	Title string `json:"title" jsonschema:"标题"`
	// Excerpt 是纯文本摘要。
	Excerpt string `json:"excerpt" jsonschema:"纯文本摘要，最多 180 字符"`
	// ContentLength 是正文字符数。
	ContentLength int `json:"content_length" jsonschema:"正文字符数"`
	// Author 是作者信息。
	Author authorOutput `json:"author" jsonschema:"作者信息"`
	// CreatedAt 是发布时间。
	CreatedAt time.Time `json:"created_at" jsonschema:"发布时间，RFC3339 UTC"`
	// ViewCount 是阅读数。
	ViewCount int64 `json:"view_count" jsonschema:"阅读数"`
}

// newPostSummaryOutput 构造列表项。
func newPostSummaryOutput(p *post.Post) postSummaryOutput {
	return postSummaryOutput{
		ID:            p.ID,
		Title:         p.Title,
		Excerpt:       textutil.Excerpt(p.Content, mcpExcerptRunes),
		ContentLength: textutil.RuneCount(p.Content),
		Author:        newAuthorOutput(p.Author),
		CreatedAt:     p.CreatedAt.UTC(),
		ViewCount:     p.ViewCount,
	}
}

// postOutput 是帖子详情（含正文）。
type postOutput struct {
	// ID 是帖子主键。
	ID uint `json:"id" jsonschema:"帖子 ID"`
	// Title 是标题。
	Title string `json:"title" jsonschema:"标题"`
	// Content 是完整正文（Markdown）。
	Content string `json:"content" jsonschema:"完整正文，Markdown 原文"`
	// Excerpt 是纯文本摘要。
	Excerpt string `json:"excerpt" jsonschema:"纯文本摘要，最多 180 字符"`
	// ContentLength 是正文字符数。
	ContentLength int `json:"content_length" jsonschema:"正文字符数"`
	// Author 是作者信息。
	Author authorOutput `json:"author" jsonschema:"作者信息"`
	// CreatedAt 是发布时间。
	CreatedAt time.Time `json:"created_at" jsonschema:"发布时间，RFC3339 UTC"`
	// UpdatedAt 是更新时间。
	UpdatedAt time.Time `json:"updated_at" jsonschema:"更新时间，RFC3339 UTC"`
	// ViewCount 是阅读数。
	ViewCount int64 `json:"view_count" jsonschema:"阅读数"`
}

// newPostOutput 构造帖子详情输出。
func newPostOutput(p *post.Post) postOutput {
	return postOutput{
		ID:            p.ID,
		Title:         p.Title,
		Content:       p.Content,
		Excerpt:       textutil.Excerpt(p.Content, mcpExcerptRunes),
		ContentLength: textutil.RuneCount(p.Content),
		Author:        newAuthorOutput(p.Author),
		CreatedAt:     p.CreatedAt.UTC(),
		UpdatedAt:     p.UpdatedAt.UTC(),
		ViewCount:     p.ViewCount,
	}
}

// replyOutput 是单条回帖输出。
type replyOutput struct {
	// ID 是回帖主键。
	ID uint `json:"id" jsonschema:"回帖 ID"`
	// PostID 是所属帖子 ID。
	PostID uint `json:"post_id" jsonschema:"所属帖子 ID"`
	// Content 是完整回帖正文。
	Content string `json:"content" jsonschema:"完整回帖正文，Markdown 原文"`
	// Author 是作者信息。
	Author authorOutput `json:"author" jsonschema:"作者信息"`
	// CreatedAt 是回帖时间。
	CreatedAt time.Time `json:"created_at" jsonschema:"回帖时间，RFC3339 UTC"`
	// UpdatedAt 是更新时间。
	UpdatedAt time.Time `json:"updated_at" jsonschema:"更新时间，RFC3339 UTC"`
}

// newReplyOutput 构造回帖输出。
func newReplyOutput(r *post.Reply) replyOutput {
	return replyOutput{
		ID:        r.ID,
		PostID:    r.PostID,
		Content:   r.Content,
		Author:    newAuthorOutput(r.Author),
		CreatedAt: r.CreatedAt.UTC(),
		UpdatedAt: r.UpdatedAt.UTC(),
	}
}

// listRepliesOutput 是回帖分页输出。
type listRepliesOutput struct {
	// Items 是当前页回帖。
	Items []replyOutput `json:"items" jsonschema:"当前页回帖，按时间正序"`
	// Total 是回帖总数。
	Total int64 `json:"total" jsonschema:"回帖总数"`
	// Page 是当前页码。
	Page int `json:"page" jsonschema:"当前页码"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size" jsonschema:"每页条数"`
}

// newListRepliesOutput 构造回帖列表输出；无数据时 items 为空数组。
func newListRepliesOutput(result *post.ReplyListResult) listRepliesOutput {
	items := make([]replyOutput, 0, len(result.Items))
	for i := range result.Items {
		items = append(items, newReplyOutput(&result.Items[i]))
	}
	return listRepliesOutput{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
}

// listPostsOutput 是分页列表输出。
type listPostsOutput struct {
	// Items 是当前页帖子。
	Items []postSummaryOutput `json:"items" jsonschema:"当前页帖子摘要，按发布时间倒序"`
	// Total 是筛选后的总条数。
	Total int64 `json:"total" jsonschema:"筛选后的总条数"`
	// Page 是当前页码。
	Page int `json:"page" jsonschema:"当前页码"`
	// PageSize 是每页条数。
	PageSize int `json:"page_size" jsonschema:"每页条数"`
}

// newListPostsOutput 构造分页输出；无数据时 items 为空数组。
func newListPostsOutput(result *post.ListResult) listPostsOutput {
	items := make([]postSummaryOutput, 0, len(result.Items))
	for i := range result.Items {
		items = append(items, newPostSummaryOutput(&result.Items[i]))
	}
	return listPostsOutput{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}
}

// deletePostOutput 是删除结果。
type deletePostOutput struct {
	// ID 是被删除的帖子 ID。
	ID uint `json:"id" jsonschema:"被删除的帖子 ID"`
	// Deleted 恒为 true（失败会以工具错误返回）。
	Deleted bool `json:"deleted" jsonschema:"是否已删除"`
}
