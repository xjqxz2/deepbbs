package requests

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"deepbbs/internal/post"

	"github.com/gin-gonic/gin"
)

// CreatePostRequest 是发帖请求体。
type CreatePostRequest struct {
	// Title 是标题原文，服务层会 trim 并校验长度。
	Title string `json:"title"`
	// Content 是正文原文（Markdown/纯文本）。
	Content string `json:"content"`
}

// Bind 解析 JSON 请求体。
func (r *CreatePostRequest) Bind(c *gin.Context) error {
	return c.ShouldBindJSON(r)
}

// PostIDRequest 是路径参数 :id。
type PostIDRequest struct {
	// ID 是帖子主键，必须为正整数。
	ID uint
}

// Bind 解析并校验路径参数。
func (r *PostIDRequest) Bind(c *gin.Context) error {
	raw := strings.TrimSpace(c.Param("id"))
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || parsed == 0 {
		return fmt.Errorf("帖子 ID 必须为正整数")
	}
	r.ID = uint(parsed)
	return nil
}

// ListPostsRequest 是列表查询参数。
//
// 使用指针/显式默认值而非 binding 标签，是为了区分“未传”和“传了非法值”：
// 例如 page=0 属于非法参数，而缺少 page 应使用默认值 1。
type ListPostsRequest struct {
	// Page 是页码，默认 1，必须 >=1。
	Page int
	// PageSize 是每页条数，默认 20，范围 1-50。
	PageSize int
	// Keyword 是标题/正文包含匹配关键词，最长 64 字符。
	Keyword string
	// Author 是按作者用户名精确筛选，最长 32 字符。
	Author string
}

// Bind 解析 query 参数。
func (r *ListPostsRequest) Bind(c *gin.Context) error {
	query := c.Request.URL.Query()

	page, err := parseIntQuery(query, "page", 1)
	if err != nil {
		return err
	}
	if page < 1 {
		return fmt.Errorf("page 必须大于或等于 1")
	}

	pageSize, err := parseIntQuery(query, "page_size", post.DefaultPageSize)
	if err != nil {
		return err
	}
	if pageSize < 1 || pageSize > post.MaxPageSize {
		return fmt.Errorf("page_size 必须在 1-%d 之间", post.MaxPageSize)
	}

	keyword := strings.TrimSpace(query.Get("keyword"))
	if utf8.RuneCountInString(keyword) > post.MaxKeywordRunes {
		return fmt.Errorf("keyword 不能超过 %d 个字符", post.MaxKeywordRunes)
	}

	author := strings.TrimSpace(query.Get("author"))
	if utf8.RuneCountInString(author) > post.MaxAuthorRunes {
		return fmt.Errorf("author 不能超过 %d 个字符", post.MaxAuthorRunes)
	}

	r.Page = page
	r.PageSize = pageSize
	r.Keyword = keyword
	r.Author = author
	return nil
}

// parseIntQuery 读取单个整数查询参数。
//
// 行为：
//   - 参数缺失或为空字符串时返回 defaultValue；
//   - 重复传参、非整数时返回错误（由控制器统一映射为 40001）；
//   - 范围校验由调用方按字段语义完成。
func parseIntQuery(query url.Values, name string, defaultValue int) (int, error) {
	values, exists := query[name]
	if !exists || len(values) == 0 {
		return defaultValue, nil
	}
	first := strings.TrimSpace(values[0])
	if first == "" {
		return defaultValue, nil
	}
	if len(values) > 1 {
		return 0, fmt.Errorf("%s 只能出现一次", name)
	}
	parsed, err := strconv.Atoi(first)
	if err != nil {
		return 0, fmt.Errorf("%s 必须为整数", name)
	}
	return parsed, nil
}
