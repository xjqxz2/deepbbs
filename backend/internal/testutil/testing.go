// Package testutil 提供测试专用的数据库与服务装配辅助。
//
// 该包只应被 *_test.go 引用；生产代码不得依赖它。
package testutil

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/user"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// dbCounter 为每个测试生成独立的内存数据库名，避免测试之间互相污染。
var dbCounter atomic.Int64

// NewDB 创建一个隔离的内存 SQLite，并完成 users/posts 迁移。
//
// 使用 mode=memory&cache=shared 让同一进程内的连接共享内存库；
// 连接池限制为 1，与生产配置保持一致（SQLite 单写者）。
func NewDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := fmt.Sprintf("file:deepbbs_test_%d?mode=memory&cache=shared", dbCounter.Add(1))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger:  gormlogger.Default.LogMode(gormlogger.Silent),
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("获取测试数据库连接失败: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := db.AutoMigrate(&user.User{}, &post.Post{}, &post.Reply{}); err != nil {
		t.Fatalf("测试数据库迁移失败: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			t.Logf("关闭测试数据库失败: %v", closeErr)
		}
	})
	return db
}

// NewIssuer 创建测试用 JWT 签发器（固定密钥，避免随机性影响断言）。
func NewIssuer() *auth.Issuer {
	return auth.NewIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Hour)
}

// NewServices 装配用户与帖子服务，供服务层/接口层/MCP 层测试复用。
func NewServices(t *testing.T) (*user.Service, *post.Service, *auth.Issuer) {
	t.Helper()
	db := NewDB(t)
	issuer := NewIssuer()
	users := user.NewService(db, issuer)
	posts := post.NewService(db, users)
	return users, posts, issuer
}
