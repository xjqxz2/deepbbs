package c

import (
	"deepbbs/apis/middleware"
	"deepbbs/apis/requests"
	"deepbbs/apis/responses"
	"deepbbs/internal/post"

	"github.com/gin-gonic/gin"
)

// ReplyController 处理帖子回帖接口。
type ReplyController struct {
	// posts 是帖子/回帖业务服务。
	posts *post.Service
}

// NewReplyController 构造回帖控制器。
func NewReplyController(posts *post.Service) *ReplyController {
	return &ReplyController{posts: posts}
}

// List 处理 GET /api/v1/posts/:id/replies。
func (h *ReplyController) List(c *gin.Context) {
	var pathReq requests.PostIDRequest
	if err := pathReq.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}
	var queryReq requests.ListRepliesRequest
	if err := queryReq.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}

	result, err := h.posts.ListReplies(c.Request.Context(), pathReq.ID, post.ReplyListQuery{
		Page:     queryReq.Page,
		PageSize: queryReq.PageSize,
	})
	if err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.NewReplyListResponse(result))
}

// Create 处理 POST /api/v1/posts/:id/replies，需要登录。
func (h *ReplyController) Create(c *gin.Context) {
	current, ok := middleware.CurrentUser(c)
	if !ok {
		responses.Fail(c, responses.CodeUnauthenticated, "未登录：请先登录")
		return
	}

	var pathReq requests.PostIDRequest
	if err := pathReq.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, err.Error())
		return
	}
	var bodyReq requests.CreateReplyRequest
	if err := bodyReq.Bind(c); err != nil {
		responses.Fail(c, responses.CodeInvalidArgument, "请求体解析失败：需要 JSON 字段 content")
		return
	}

	created, err := h.posts.CreateReply(c.Request.Context(), pathReq.ID, current.ID, post.CreateReplyInput{
		Content: bodyReq.Content,
	})
	if err != nil {
		respondPostError(c, err)
		return
	}
	responses.OK(c, responses.NewReplyResponse(created))
}
