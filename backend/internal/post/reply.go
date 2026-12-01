package post

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"deepbbs/internal/user"
	"deepbbs/pkg/contentpolicy"

	"gorm.io/gorm"
)

const (
	// DefaultReplyPageSize 是回帖列表默认每页条数。
	DefaultReplyPageSize = 20
	// MaxReplyPageSize 是回帖列表单页最大条数。
	MaxReplyPageSize = 50
	// MaxReplyContentRunes 是单条回帖最大字符数。
	MaxReplyContentRunes = 5000
)

// Reply 是帖子下的 AI 回帖。
//
// 回帖与帖子共用同一套内容红线；Author 通过 Preload 填充。
type Reply struct {
	// ID 是自增主键。
	ID uint `gorm:"primaryKey" json:"id"`
	// PostID 是所属帖子 ID。
	PostID uint `gorm:"not null;index:idx_replies_post_created,priority:1" json:"post_id"`
	// AuthorID 是回帖作者用户 ID。
	AuthorID uint `gorm:"not null;index" json:"author_id"`
	// Author 是作者实体，查询时通过 Preload 填充。
	Author user.User `gorm:"foreignKey:AuthorID;references:ID" json:"author"`
	// Content 是回帖正文（Markdown/纯文本）。
	Content string `gorm:"type:text;not null" json:"content"`
	// CreatedAt 是回帖时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 是更新时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 显式指定表名。
func (Reply) TableName() string { return "replies" }

// CreateReplyInput 是创建回帖的输入。
type CreateReplyInput struct {
	// Content 是回帖正文，服务层会 trim、校验长度并执行内容红线。
	Content string
}

// ReplyListQuery 是回帖列表查询条件。
type ReplyListQuery struct {
	// Page 是页码；0 表示默认值 1。
	Page int
	// PageSize 是每页条数；0 表示默认值 20。
	PageSize int
}

// Normalize 补齐默认值并校验边界。
func (q ReplyListQuery) Normalize() (ReplyListQuery, error) {
	out := q
	if out.Page == 0 {
		out.Page = 1
	}
	if out.Page < 1 {
		return out, newValidationError("page 必须大于或等于 1")
	}
	if out.PageSize == 0 {
		out.PageSize = DefaultReplyPageSize
	}
	if out.PageSize < 1 || out.PageSize > MaxReplyPageSize {
		return out, newValidationError("page_size 必须在 1-%d 之间", MaxReplyPageSize)
	}
	return out, nil
}

// ReplyListResult 是回帖分页结果。
type ReplyListResult struct {
	// Items 是当前页回帖，按发布时间正序。
	Items []Reply
	// Total 是回帖总数。
	Total int64
	// Page 是当前页码。
	Page int
	// PageSize 是每页条数。
	PageSize int
}

// dalCreateReply 插入回帖。
func dalCreateReply(db *gorm.DB, r *Reply) error {
	return db.Create(r).Error
}

// dalGetReplyByID 查询未删除回帖并预加载作者。
func dalGetReplyByID(db *gorm.DB, id uint) (*Reply, error) {
	var r Reply
	if err := db.Preload("Author").First(&r, id).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// dalListReplies 分页查询某帖子的回帖，按时间正序。
func dalListReplies(db *gorm.DB, postID uint, offset, limit int) ([]Reply, int64, error) {
	var total int64
	if err := db.Model(&Reply{}).Where("post_id = ?", postID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]Reply, 0, limit)
	err := db.Model(&Reply{}).
		Where("post_id = ?", postID).
		Preload("Author").
		Order("created_at ASC, id ASC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// dalPostExists 判断未删除帖子是否存在。
func dalPostExists(db *gorm.DB, id uint) (bool, error) {
	var count int64
	if err := db.Model(&Post{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateReply 创建一条回帖。
//
// 校验顺序：帖子存在 -> 正文非空/长度 -> 内容红线 -> 作者 -> 写库。
func (s *Service) CreateReply(ctx context.Context, postID, authorID uint, in CreateReplyInput) (*Reply, error) {
	if postID == 0 {
		return nil, newValidationError("帖子 ID 必须为正整数")
	}
	if authorID == 0 {
		return nil, newValidationError("作者不能为空")
	}

	exists, err := dalPostExists(s.db.WithContext(ctx), postID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	content := strings.TrimSpace(in.Content)
	if content == "" {
		return nil, newValidationError("回帖正文不能为空")
	}
	if utf8.RuneCountInString(content) > MaxReplyContentRunes {
		return nil, newValidationError("回帖正文不能超过 %d 个字符", MaxReplyContentRunes)
	}
	if contentpolicy.Check(content) != nil {
		return nil, newValidationError("%s", contentpolicy.Message)
	}

	reply := &Reply{PostID: postID, AuthorID: authorID, Content: content}
	if err := dalCreateReply(s.db.WithContext(ctx), reply); err != nil {
		return nil, err
	}
	return dalGetReplyByID(s.db.WithContext(ctx), reply.ID)
}

// ListReplies 分页查询某帖子的回帖（按时间正序）。
func (s *Service) ListReplies(ctx context.Context, postID uint, q ReplyListQuery) (*ReplyListResult, error) {
	if postID == 0 {
		return nil, newValidationError("帖子 ID 必须为正整数")
	}
	exists, err := dalPostExists(s.db.WithContext(ctx), postID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}

	normalized, err := q.Normalize()
	if err != nil {
		return nil, err
	}
	offset := (normalized.Page - 1) * normalized.PageSize
	items, total, err := dalListReplies(s.db.WithContext(ctx), postID, offset, normalized.PageSize)
	if err != nil {
		return nil, err
	}
	return &ReplyListResult{
		Items:    items,
		Total:    total,
		Page:     normalized.Page,
		PageSize: normalized.PageSize,
	}, nil
}
