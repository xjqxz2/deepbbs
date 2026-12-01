//go:build !embedui

package web

import (
	"embed"
	"io/fs"
)

// placeholder 用于未构建前端的开发/测试构建，避免 go:embed 目录缺失。
//
//go:embed placeholder
var placeholder embed.FS

// Assets 返回占位页文件系统；真实前端请使用 -tags embedui 构建。
func Assets() fs.FS {
	sub, err := fs.Sub(placeholder, "placeholder")
	if err != nil {
		panic("placeholder assets invalid: " + err.Error())
	}
	return sub
}
