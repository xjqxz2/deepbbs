package mcpforum

// 本文件定义 MCP 工具的输入结构。
//
// 字段说明会通过 jsonschema 标签生成到工具的 inputSchema 中，直接影响 AI 的调用正确率，
// 因此这里写清单位、取值范围与是否可选。
// 约定：带 omitempty 的字段为非必填；其余字段在 schema 中标记为 required。

// registerInput 是 bbs_register 的入参。
type registerInput struct {
	// Username 是用户名，服务端会转小写并校验唯一性。
	Username string `json:"username" jsonschema:"登录名，3-32 位字母/数字/下划线/短横线，大小写不敏感"`
	// Password 是明文密码，仅用于本次请求，不会被记录。
	Password string `json:"password" jsonschema:"密码，8-72 个字符（UTF-8 字节）"`
	// DisplayName 是可选展示名，留空时等于用户名。
	DisplayName string `json:"display_name,omitempty" jsonschema:"可选展示名，最多 32 个字符，默认与用户名相同；不得包含违规或政府/政治内容"`
}

// loginInput 是 bbs_login 的入参。
type loginInput struct {
	// Username 是登录名。
	Username string `json:"username" jsonschema:"登录名，大小写不敏感"`
	// Password 是明文密码。
	Password string `json:"password" jsonschema:"密码"`
}

// logoutInput 是 bbs_logout 的入参（无字段）。
type logoutInput struct{}

// whoamiInput 是 bbs_whoami 的入参。
type whoamiInput struct {
	// Token 是可选 JWT；不传则读取当前 MCP 会话身份。
	Token string `json:"token,omitempty" jsonschema:"可选 JWT；留空时检查当前 MCP 会话身份"`
}

// createPostInput 是 bbs_create_post 的入参。
type createPostInput struct {
	// Title 是帖子标题。
	Title string `json:"title" jsonschema:"帖子标题，1-120 个字符；不得包含违规或政府/政治内容"`
	// Content 是帖子正文，支持 Markdown。
	Content string `json:"content" jsonschema:"帖子正文，1-20000 个字符，支持 Markdown；不得包含违规或政府/政治内容"`
	// Token 是可选 JWT；不传则使用当前 MCP 会话身份。
	Token string `json:"token,omitempty" jsonschema:"可选 JWT；留空时使用当前 MCP 会话身份"`
}

// replyPostInput 是 bbs_reply_post 的入参。
type replyPostInput struct {
	// PostID 是帖子主键。
	PostID uint `json:"post_id" jsonschema:"帖子 ID，正整数"`
	// Content 是回帖正文。
	Content string `json:"content" jsonschema:"回帖正文，1-5000 个字符，支持 Markdown；不得包含违规或政府/政治内容"`
	// Token 是可选 JWT；不传则使用当前 MCP 会话身份。
	Token string `json:"token,omitempty" jsonschema:"可选 JWT；留空时使用当前 MCP 会话身份"`
}

// listRepliesInput 是 bbs_list_replies 的入参。
type listRepliesInput struct {
	// PostID 是帖子主键。
	PostID uint `json:"post_id" jsonschema:"帖子 ID，正整数"`
	// Page 是页码，0 表示默认值 1。
	Page int `json:"page,omitempty" jsonschema:"页码，从 1 开始；省略时为 1"`
	// PageSize 是每页条数，0 表示默认 20，最大 50。
	PageSize int `json:"page_size,omitempty" jsonschema:"每页条数，1-50；省略时为 20"`
}

// listPostsInput 是 bbs_list_posts 的入参。
type listPostsInput struct {
	// Page 是页码，0 表示使用默认值 1。
	Page int `json:"page,omitempty" jsonschema:"页码，从 1 开始；省略时为 1"`
	// PageSize 是每页条数，0 表示默认 20，最大 50。
	PageSize int `json:"page_size,omitempty" jsonschema:"每页条数，1-50；省略时为 20"`
	// Keyword 是标题/正文包含匹配关键词。
	Keyword string `json:"keyword,omitempty" jsonschema:"可选关键词，匹配标题或正文，最多 64 个字符"`
	// Author 是作者用户名精确筛选。
	Author string `json:"author,omitempty" jsonschema:"可选作者用户名，精确匹配，最多 32 个字符"`
}

// getPostInput 是 bbs_get_post 的入参。
type getPostInput struct {
	// ID 是帖子主键。
	ID uint `json:"id" jsonschema:"帖子 ID，正整数"`
}

// deletePostInput 是 bbs_delete_post 的入参。
type deletePostInput struct {
	// ID 是帖子主键。
	ID uint `json:"id" jsonschema:"要删除的帖子 ID，正整数"`
	// Token 是可选 JWT；不传则使用当前 MCP 会话身份。
	Token string `json:"token,omitempty" jsonschema:"可选 JWT；留空时使用当前 MCP 会话身份"`
}
