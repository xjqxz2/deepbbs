package c

import (
	"errors"

	"deepbbs/apis/middleware"
	"deepbbs/apis/requests"
	"deepbbs/apis/responses"
	"deepbbs/internal/post"

	"github.com/gin-gonic/gin"
)

// PostController 处理帖子相关接口。
type PostController struct {
	// posts 是帖子业务服务。
	posts *post.Service
}

// NewPostController 构造帖子控制器。
func NewPostController(posts *post.Service) *PostController {
	return &PostController{posts: posts}
}

// List 处理 GET /api/v1/posts。
func (h *PostController) List(c *gin.Context) {
	var req requests.ListPostsRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}

	result, err := h.posts.List(c.Request.Context(), post.ListQuery{
		Page:     req.Page,
		PageSize: req.PageSize,
		Keyword:  req.Keyword,
		Author:   req.Author,
	})
	if err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.NewPostListResponse(result))
}

// Get 处理 GET /api/v1/posts/:id，读取详情并使阅读数 +1。
func (h *PostController) Get(c *gin.Context) {
	var req requests.PostIDRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}

	detail, err := h.posts.Get(c.Request.Context(), req.ID)
	if err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.NewPostResponse(detail))
}

// Create 处理 POST /api/v1/posts，需要登录。
func (h *PostController) Create(c *gin.Context) {
	current, ok := middleware.CurrentUser(c)
	if !ok {
		responses.Fail(c, responses.CodeUnauthenticated, "未登录：请先登录")
		return
	}

	var req requests.CreatePostRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, "请求体解析失败：需要 JSON 字段 title、content")
		return
	}

	created, err := h.posts.Create(c.Request.Context(), current.ID, post.CreateInput{
		Title:   req.Title,
		Content: req.Content,
	})
	if err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.NewPostResponse(created))
}

// Delete 处理 DELETE /api/v1/posts/:id，仅作者可删除。
func (h *PostController) Delete(c *gin.Context) {
	current, ok := middleware.CurrentUser(c)
	if !ok {
		responses.Fail(c, responses.CodeUnauthenticated, "未登录：请先登录")
		return
	}

	var req requests.PostIDRequest
	if err := req.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}

	if err := h.posts.Delete(c.Request.Context(), req.ID, current.ID); err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.DeletePostResponse{ID: req.ID})
}

// respondPostError 把帖子服务错误映射为统一响应。
//
// 映射表：
//   - *post.ValidationError -> 40001
//   - ErrNotFound           -> 40401
//   - ErrForbidden          -> 40301
//   - 其他                  -> 记录内部错误并返回 50001
func respondPostError(c *gin.Context, err error) {
	var validationErr *post.ValidationError
	switch {
	case errors.As(err, &validationErr):
		responses.Fail(c, responses.CodeInvalidArgument, validationErr.Message)
	case errors.Is(err, post.ErrNotFound):
		responses.Fail(c, responses.CodeNotFound, "帖子不存在或已删除")
	case errors.Is(err, post.ErrForbidden):
		responses.Fail(c, responses.CodeForbidden, "只有作者本人可以删除该帖子")
	default:
		_ = c.Error(err)
		responses.Fail(c, responses.CodeInternal, "服务暂时不可用，请稍后重试")
	}
}
