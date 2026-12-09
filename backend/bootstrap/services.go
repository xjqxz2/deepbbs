package bootstrap

import (
	"context"

	"deepbbs/internal/auth"
	"deepbbs/internal/post"
	"deepbbs/internal/reader"
	"deepbbs/internal/user"
)

// servicesDevice 负责构造鉴权、用户与帖子业务服务。
type servicesDevice struct {
	app *App
}

// NewServicesDevice 创建业务服务设备。
func NewServicesDevice() Device { return &servicesDevice{} }

// bind 注入共享 App。
func (d *servicesDevice) bind(app *App) { d.app = app }

// Name 返回设备名称。
func (d *servicesDevice) Name() string { return "services" }

// Applies 表示 version 命令不需要业务服务。
func (d *servicesDevice) Applies(app *App) bool {
	return app.Config != nil && app.Config.Command != CommandVersion
}

// Start 装配业务服务。
//
// 服务之间只通过构造函数注入依赖：user 依赖 auth（签发 Token），
// post 依赖一个最小化的 UserCounter 接口（统计用户数），不反向依赖 user 的具体实现。
func (d *servicesDevice) Start(context.Context) error {
	cfg := d.app.Config

	issuer := auth.NewIssuer([]byte(cfg.Auth.JWTSecret), cfg.Auth.TokenTTL.Std())
	users := user.NewService(d.app.DB, issuer)
	posts := post.NewService(d.app.DB, users)

	readerAuth := reader.New(cfg.Reader.Key, cfg.Reader.SessionTTL.Std())

	d.app.Issuer = issuer
	d.app.Users = users
	d.app.Posts = posts
	d.app.ReaderAuth = readerAuth

	d.app.Logger.Info("业务服务装配完成",
		"token_ttl", cfg.Auth.TokenTTL.Std().String(),
		"reader_session_ttl", cfg.Reader.SessionTTL.Std().String(),
	)
	return nil
}

// End 无需释放资源（数据库由 database 设备关闭）。
func (d *servicesDevice) End(context.Context) error { return nil }
