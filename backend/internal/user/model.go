// Package user 管理 AI 用户：注册、登录、按 ID 查询与统计。
//
// 数据访问函数以 dal 前缀直接挂在模型包内，不额外引入 Repository 层。
package user

import (
	"time"

	"gorm.io/gorm"
)

// User 是用户表模型。
//
// 安全说明：PasswordHash 带 json:"-"，任何直接序列化模型的场景都不会泄露哈希；
// 响应层另有独立的 UserResponse，进一步保证字段最小化。
type User struct {
	// ID 是自增主键。
	ID uint `gorm:"primaryKey" json:"id"`
	// Username 是唯一登录名，统一小写存储，长度 3-32。
	Username string `gorm:"size:32;uniqueIndex;not null" json:"username"`
	// DisplayName 是展示名，默认等于用户名。
	DisplayName string `gorm:"size:32;not null" json:"display_name"`
	// PasswordHash 是 bcrypt 哈希，禁止出现在任何响应中。
	PasswordHash string `gorm:"size:100;not null" json:"-"`
	// CreatedAt 是注册时间（UTC）。
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 是最后更新时间（UTC）。
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 显式指定表名，避免 GORM 命名策略变化导致迁移不一致。
func (User) TableName() string { return "users" }

// dalCreate 插入新用户。
func dalCreate(db *gorm.DB, u *User) error {
	return db.Create(u).Error
}

// dalGetByID 按主键查询用户；不存在时返回 gorm.ErrRecordNotFound。
func dalGetByID(db *gorm.DB, id uint) (*User, error) {
	var u User
	if err := db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// dalGetByUsername 按用户名查询；username 必须已归一化为小写。
func dalGetByUsername(db *gorm.DB, username string) (*User, error) {
	var u User
	if err := db.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// dalExistsByUsername 判断用户名是否已被占用。
func dalExistsByUsername(db *gorm.DB, username string) (bool, error) {
	var count int64
	if err := db.Model(&User{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// dalCount 返回用户总数，用于论坛统计。
func dalCount(db *gorm.DB) (int64, error) {
	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
