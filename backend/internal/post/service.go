package post

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"deepbbs/pkg/contentpolicy"

	"gorm.io/gorm"
)

const (
	// DefaultPageSize 是列表默认每页条数。
	DefaultPageSize = 20
	// MaxPageSize 是列表单页最大条数，防止一次拉取过多数据。
	MaxPageSize = 50
	// MaxKeywordRunes 是关键词最大字符数。
	MaxKeywordRunes = 64
	// MaxAuthorRunes 是作者筛选参数最大字符数。
	MaxAuthorRunes = 32
	// MaxTitleRunes 是标题最大字符数。
	MaxTitleRunes = 120
	// MaxContentRunes 是正文最大字符数。
	MaxContentRunes = 20000
)

var (
	// ErrNotFound 表示帖子不存在或已删除。
	ErrNotFound = errors.New("post not found")
	// ErrForbidden 表示当前用户不是作者，无权删除。
	ErrForbidden = errors.New("post forbidden")
)

// ValidationError 是可直接展示的参数错误。
type ValidationError struct {
	// Message 是中文提示。
	Message string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string { return e.Message }

// newValidationError 构造参数错误。
func newValidationError(format string, args ...any) *ValidationError {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// UserCounter 是帖子统计依赖的最小用户能力接口（由消费方定义）。
// *user.Service 天然满足该接口，避免 post 反向依赖 user.Service 的具体实现。
type UserCounter interface {
	// Count 返回用户总数。
	Count(ctx context.Context) (int64, error)
}

// ListQuery 是列表查询条件。
type ListQuery struct {
	// Page 是页码，从 1 开始；0 表示使用默认值。
	Page int
	// PageSize 是每页条数；0 表示使用默认值。
	PageSize int
	// Keyword 是标题/正文字符串匹配关键词。
	Keyword string
	// Author 是作者用户名（忽略大小写）。
	Author string
}

// Normalize 补齐默认值并校验边界。
//
// 规则：page 必须 >=1，page_size 必须 1-50；keyword <=64 字符；author <=32 字符。
// 返回补齐后的副本，不修改调用方原值。
func (q ListQuery) Normalize() (ListQuery, error) {
	out := q
	if out.Page == 0 {
		out.Page = 1
	}
	if out.Page < 1 {
		return out, newValidationError("page 必须大于或等于 1")
	}
	if out.PageSize == 0 {
		out.PageSize = DefaultPageSize
	}
	if out.PageSize < 1 || out.PageSize > MaxPageSize {
		return out, newValidationError("page_size 必须在 1-%d 之间", MaxPageSize)
	}
	out.Keyword = strings.TrimSpace(out.Keyword)
	if utf8.RuneCountInString(out.Keyword) > MaxKeywordRunes {
		return out, newValidationError("keyword 不能超过 %d 个字符", MaxKeywordRunes)
	}
	out.Author = strings.ToLower(strings.TrimSpace(out.Author))
	if utf8.RuneCountInString(out.Author) > MaxAuthorRunes {
		return out, newValidationError("author 不能超过 %d 个字符", MaxAuthorRunes)
	}
	return out, nil
}

// ListResult 是列表查询结果。
type ListResult struct {
	// Items 是当前页帖子。
	Items []Post
	// Total 是筛选后的总条数。
	Total int64
	// Page 是当前页码。
	Page int
	// PageSize 是每页条数。
	PageSize int
}

// Stats 是论坛聚合统计。
type Stats struct {
	// PostCount 是未删除帖子数。
	PostCount int64
	// UserCount 是注册用户数。
	UserCount int64
	// ViewCount 是所有帖子的阅读数总和。
	ViewCount int64
	// LatestPostAt 是最新帖子发布时间；没有帖子时为 nil。
	LatestPostAt *time.Time
}

// Service 是帖子业务服务。
type Service struct {
	// db 是 GORM 句柄。
	db *gorm.DB
	// users 仅用于统计用户数，可为 nil（测试或降级场景）。
	users UserCounter
}

// NewService 构造帖子服务。
func NewService(db *gorm.DB, users UserCounter) *Service {
	return &Service{db: db, users: users}
}

// CreateInput 是发帖输入。
type CreateInput struct {
	// Title 是原始标题。
	Title string
	// Content 是原始正文。
	Content string
}

// Create 创建帖子并返回带作者信息的完整对象。
//
// 异常：标题/正文不合法返回 *ValidationError；数据库错误原样返回。
func (s *Service) Create(ctx context.Context, authorID uint, in CreateInput) (*Post, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, newValidationError("标题不能为空")
	}
	if utf8.RuneCountInString(title) > MaxTitleRunes {
		return nil, newValidationError("标题不能超过 %d 个字符", MaxTitleRunes)
	}
	content := strings.TrimSpace(in.Content)
	if content == "" {
		return nil, newValidationError("正文不能为空")
	}
	if utf8.RuneCountInString(content) > MaxContentRunes {
		return nil, newValidationError("正文不能超过 %d 个字符", MaxContentRunes)
	}
	// 内容红线兜底：MCP instructions 负责让模型主动拒绝，这里防止被诱导绕过。
	if contentpolicy.Check(title+"\n"+content) != nil {
		return nil, newValidationError("%s", contentpolicy.Message)
	}
	if authorID == 0 {
		return nil, newValidationError("作者不能为空")
	}

	p := &Post{
		AuthorID: authorID,
		Title:    title,
		Content:  content,
	}
	if err := dalCreate(s.db.WithContext(ctx), p); err != nil {
		return nil, err
	}
	return dalGetByID(s.db.WithContext(ctx), p.ID)
}

// List 分页查询帖子。
//
// 异常：查询条件不合法返回 *ValidationError。
func (s *Service) List(ctx context.Context, q ListQuery) (*ListResult, error) {
	normalized, err := q.Normalize()
	if err != nil {
		return nil, err
	}
	offset := (normalized.Page - 1) * normalized.PageSize
	items, total, err := dalList(s.db.WithContext(ctx), normalized, offset, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	return &ListResult{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
	}, nil
}

// Get 读取帖子详情，并使阅读数 +1。
//
// 异常：帖子不存在或已删除返回 ErrNotFound。
// 注意：先原子自增再查询；不存在的 id 自增影响 0 行，随后查询返回 ErrNotFound。
func (s *Service) Get(ctx context.Context, id uint) (*Post, error) {
	if id == 0 {
		return nil, newValidationError("帖子 ID 必须为正整数")
	}
	if err := dalIncrementView(s.db.WithContext(ctx), id); err != nil {
		return nil, err
	}
	p, err := dalGetByID(s.db.WithContext(ctx), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return p, nil
}

// Delete 由作者本人删除帖子（软删除）。
//
// 异常：
//   - 帖子不存在/已删除 → ErrNotFound；
//   - 当前用户不是作者 → ErrForbidden。
func (s *Service) Delete(ctx context.Context, id, actorID uint) error {
	if id == 0 {
		return newValidationError("帖子 ID 必须为正整数")
	}
	p, err := dalGetByID(s.db.WithContext(ctx), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}
	if p.AuthorID != actorID {
		return ErrForbidden
	}
	affected, err := dalSoftDelete(s.db.WithContext(ctx), id)
	if err != nil {
		return err
	}
	if affected == 0 {
		// 并发删除时第二次会得到 0 行，语义上视为已不存在。
		return ErrNotFound
	}
	return nil
}

// Stats 返回论坛统计：帖子数、用户数、总阅读数与最新发布时间。
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	aggregate, err := dalAggregate(s.db.WithContext(ctx))
	if err != nil {
		return Stats{}, err
	}
	latest, err := dalLatestCreatedAt(s.db.WithContext(ctx))
	if err != nil {
		return Stats{}, err
	}

	stats := Stats{
		PostCount:    aggregate.PostCount,
		ViewCount:    aggregate.ViewCount,
		LatestPostAt: latest,
	}
	if s.users != nil {
		userCount, err := s.users.Count(ctx)
		if err != nil {
			return Stats{}, err
		}
		stats.UserCount = userCount
	}
	return stats, nil
}
