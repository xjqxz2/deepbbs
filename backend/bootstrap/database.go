package bootstrap

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"deepbbs/internal/post"
	"deepbbs/internal/user"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// databaseDevice 负责打开 SQLite、执行迁移与健康检查所需的基础校验。
type databaseDevice struct {
	app *App
}

// NewDatabaseDevice 创建数据库设备。
func NewDatabaseDevice() Device { return &databaseDevice{} }

// bind 注入共享 App。
func (d *databaseDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *databaseDevice) Name() string { return "database" }

// Applies 表示数据库只在 serve / mcp 模式下需要；version 命令不打开数据库。
func (d *databaseDevice) Applies(app *App) bool {
	return app.Config != nil && app.Config.Command != CommandVersion
}

// Start 打开数据库连接。
//
// SQLite 选择 glebarez/sqlite（基于 modernc 的纯 Go 实现），因此 CGO_ENABLED=0
// 也能交叉编译。为规避 SQLite 单写者限制导致的 SQLITE_BUSY，连接池限制为 1。
func (d *databaseDevice) Start(context.Context) error {
	cfg := d.app.Config

	// 确保数据库文件所在目录存在，避免首次启动因目录缺失失败。
	if dir := filepath.Dir(cfg.Database.Path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("创建数据库目录 %s 失败: %w", dir, err)
		}
	}

	// WAL 提升读写并发；busy_timeout 在锁冲突时等待而非立即报错。
	dsn := fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)",
		cfg.Database.Path,
	)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		// 屏蔽 GORM 默认的慢 SQL 噪音日志；业务错误由服务层记录。
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
		// 统一使用 UTC 存储，接口层输出 RFC3339。
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		return fmt.Errorf("打开 SQLite 失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("获取底层连接失败: %w", err)
	}
	// SQLite 同时只允许一个写者；单连接可彻底避免写锁竞争。
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("数据库 Ping 失败: %w", err)
	}
	// 每个新连接都需要显式开启外键约束（连接池固定为 1 时只需设置一次，
	// 这里仍保留语句以兼容未来调整连接池）。
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("开启外键约束失败: %w", err)
	}

	if cfg.Database.AutoMigrate {
		// 迁移顺序：users 先于 posts（posts.author_id 依赖 users.id）。
		if err := db.AutoMigrate(&user.User{}, &post.Post{}, &post.Reply{}); err != nil {
			_ = sqlDB.Close()
			return fmt.Errorf("数据库自动迁移失败: %w", err)
		}
		d.app.Logger.Info("数据库自动迁移完成", "tables", "users, posts, replies")
	}

	d.app.DB = db
	d.app.Logger.Info("数据库已连接", "path", cfg.Database.Path)
	return nil
}

// End 关闭数据库连接。
func (d *databaseDevice) End(context.Context) error {
	if d.app.DB == nil {
		return nil
	}
	sqlDB, err := d.app.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
