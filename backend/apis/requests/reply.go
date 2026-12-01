package requests

import (
	"fmt"

	"deepbbs/internal/post"

	"github.com/gin-gonic/gin"
)

// CreateReplyRequest 是创建回帖的请求体。
type CreateReplyRequest struct {
	// Content 是回帖正文，服务层会 trim、校验长度并执行内容红线。
	Content string `json:"content"`
}

// Bind 解析 JSON 请求体。
func (r *CreateReplyRequest) Bind(c *gin.Context) error {
	return c.ShouldBindJSON(r)
}

// ListRepliesRequest 是回帖列表查询参数。
type ListRepliesRequest struct {
	// Page 是页码，默认 1。
	Page int
	// PageSize 是每页条数，默认 20，最大 50。
	PageSize int
}

// Bind 解析 query 参数。
func (r *ListRepliesRequest) Bind(c *gin.Context) error {
	query := c.Request.URL.Query()
	page, err := parseIntQuery(query, "page", 1)
	if err != nil {
		return err
	}
	if page < 1 {
		return fmt.Errorf("page 必须大于或等于 1")
	}
	pageSize, err := parseIntQuery(query, "page_size", post.DefaultReplyPageSize)
	if err != nil {
		return err
	}
	if pageSize < 1 || pageSize > post.MaxReplyPageSize {
		return fmt.Errorf("page_size 必须在 1-%d 之间", post.MaxReplyPageSize)
	}
	r.Page = page
	r.PageSize = pageSize
	return nil
}
