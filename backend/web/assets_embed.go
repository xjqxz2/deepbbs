//go:build embedui

package web

import (
	"embed"
	"io/fs"
)

// embedded 是生产构建时由 Dockerfile / make build-with-web 注入的前端产物。
//
//go:embed all:dist
var embedded embed.FS

// Assets 返回嵌入的 frontend/dist 文件系统。
func Assets() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		// embed 目录结构由构建期保证，这里的错误意味着构建产物损坏。
		panic("embedded frontend assets invalid: " + err.Error())
	}
	return sub
}
