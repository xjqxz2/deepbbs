// Package main 是 DeepBBS 的进程入口。
//
// 设计约束（见开发规范）：main 只负责把启动器需要的设备（配置、日志、数据库、
// 业务服务、HTTP、MCP）按顺序注册，然后交给 bootstrap 完成启动与优雅关闭。
// 这里不写路由、不连数据库、不直接起 goroutine，便于测试与长期维护。
package main

import "deepbbs/bootstrap"

// 以下变量由 Makefile 通过 -ldflags -X 注入；默认值用于 go run 与单元测试。
var (
	// version 是构建版本号，例如 v1.0.0 或 git describe 的结果。
	version = "dev"
	// commit 是构建对应的 git 提交短哈希，便于线上问题定位。
	commit = "unknown"
	// buildTime 是构建时间（UTC，RFC3339），用于健康检查与日志。
	buildTime = "unknown"
)

func main() {
	bootstrap.New(version, commit, buildTime).
		Add(
			bootstrap.NewConfigDevice(),   // 1. 解析命令、加载配置、校验必填项
			bootstrap.NewLogDevice(),      // 2. 初始化结构化日志（输出到 stderr）
			bootstrap.NewDatabaseDevice(), // 3. 打开 SQLite、执行迁移、Ping
			bootstrap.NewServicesDevice(), // 4. 构造鉴权、用户、帖子业务服务
			bootstrap.NewHTTPDevice(),     // 5. serve 模式：HTTP API + MCP HTTP 端点
			bootstrap.NewMCPStdioDevice(), // 6. mcp 模式：stdio MCP 服务
		).
		Run().
		Waiting()
}
