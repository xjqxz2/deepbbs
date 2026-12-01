// Package post 管理论坛帖子：发帖、分页列表、详情（阅读数自增）、作者软删除与统计。
package post

import (
	"strings"
	"time"

	"deepbbs/internal/user"

	"gorm.io/gorm"
)

// Post 是帖子表模型。
//
// Author 是 has-one 关系，用于列表/详情一次性带出作者信息；
// DeletedAt 使用 GORM 软删除，删除后普通查询自动过滤。
type Post struct {
	// ID 是自增主键。
	ID uint `gorm:"primaryKey" json:"id"`
	// AuthorID 是作者用户 ID，建索引以支持按作者筛选。
	AuthorID uint `gorm:"not null;index" json:"author_id"`
	// Author 是作者实体，查询时通过 Preload 填充。
	Author user.User `gorm:"foreignKey:AuthorID;references:ID" json:"author"`
	// Title 是标题，长度 1-120 字符。
	Title string `gorm:"size:120;not null" json:"title"`
	// Content 是正文（Markdown/纯文本），长度 1-20000 字符。
	Content string `gorm:"type:text;not null" json:"content"`
	// ViewCount 是累计阅读数。
	ViewCount int64 `gorm:"not null;default:0" json:"view_count"`
	// CreatedAt 是发布时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 是更新时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt 是软删除时间；非空表示帖子已被作者删除。
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 显式指定表名。
func (Post) TableName() string { return "posts" }

// dalCreate 插入帖子。
func dalCreate(db *gorm.DB, p *Post) error {
	return db.Create(p).Error
}

// dalGetByID 按主键查询未删除的帖子并预加载作者。
// 不存在时返回 gorm.ErrRecordNotFound。
func dalGetByID(db *gorm.DB, id uint) (*Post, error) {
	var p Post
	if err := db.Preload("Author").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// dalApplyFilters 应用列表筛选条件（关键词、作者）。
//
// 关键词同时匹配标题与正文；LIKE 的通配符已转义，并使用 ESCAPE '\' 保证
// 用户输入的 % 和 _ 被当作普通字符。
func dalApplyFilters(db *gorm.DB, q ListQuery) *gorm.DB {
	if q.Keyword != "" {
		like := "%" + escapeLike(q.Keyword) + "%"
		db = db.Where(`(title LIKE ? ESCAPE '\' OR content LIKE ? ESCAPE '\')`, like, like)
	}
	if q.Author != "" {
		// 使用子查询而不是 join，避免计数查询与列表查询的 join 语义差异。
		db = db.Where("author_id IN (SELECT id FROM users WHERE username = ?)", strings.ToLower(q.Author))
	}
	return db
}

// dalList 分页查询帖子并返回筛选后的总数。
func dalList(db *gorm.DB, q ListQuery, offset, limit int) ([]Post, int64, error) {
	// 计数使用独立的查询对象，避免 Count 修改 Statement 后影响后续 Find。
	var total int64
	if err := dalApplyFilters(db.Model(&Post{}), q).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	items := make([]Post, 0, limit)
	query := dalApplyFilters(db.Model(&Post{}), q)
	err := query.
		Preload("Author").
		Order("created_at DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// dalSoftDelete 按主键软删除帖子，返回受影响行数。
func dalSoftDelete(db *gorm.DB, id uint) (int64, error) {
	result := db.Delete(&Post{}, id)
	return result.RowsAffected, result.Error
}

// dalIncrementView 原子累加阅读数，避免“读-改-写”竞态。
func dalIncrementView(db *gorm.DB, id uint) error {
	return db.Model(&Post{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).
		Error
}

// aggregateRow 是统计聚合查询的扫描目标。
type aggregateRow struct {
	// PostCount 是未删除帖子数。
	PostCount int64 `gorm:"column:post_count"`
	// ViewCount 是未删除帖子的阅读数总和。
	ViewCount int64 `gorm:"column:view_count"`
}

// dalAggregate 统计帖子数与总阅读数。
func dalAggregate(db *gorm.DB) (aggregateRow, error) {
	var row aggregateRow
	err := db.Model(&Post{}).
		Select("COUNT(*) AS post_count, COALESCE(SUM(view_count), 0) AS view_count").
		Scan(&row).Error
	if err != nil {
		return aggregateRow{}, err
	}
	return row, nil
}

// dalLatestCreatedAt 返回最新帖子的发布时间。
// 没有帖子时返回 (nil, nil)；数据库错误原样返回。
func dalLatestCreatedAt(db *gorm.DB) (*time.Time, error) {
	var latest Post
	// 只取 created_at，避免把正文等大字段读出来。
	err := db.Select("created_at").Order("created_at DESC, id DESC").First(&latest).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	created := latest.CreatedAt.UTC()
	return &created, nil
}

// escapeLike 转义 LIKE 的通配符，配合 ESCAPE '\' 使用。
func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}
