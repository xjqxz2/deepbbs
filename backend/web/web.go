// Package web 负责把前端构建产物以内嵌静态资源的方式提供给浏览器。
//
// 生产构建使用 -tags embedui（Dockerfile / make build-with-web），
// 把 frontend/dist 嵌入二进制；默认构建使用占位页，保证 go test / go build
// 不依赖前端产物。
package web

import (
	"bytes"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

// Handler 返回单页应用（SPA）静态资源处理器。
//
// 行为：
//   - 命中真实文件时直接返回，assets/ 下使用一年强缓存；
//   - 无扩展名的路径回退到 index.html，支持前端 history 路由；
//   - 缺失的静态资源（带扩展名）返回 404，避免把 HTML 当 JS 返回。
func Handler(assets fs.FS) http.Handler {
	return &spaHandler{assets: assets}
}

// spaHandler 是 Handler 的实现。
type spaHandler struct {
	// assets 是前端构建产物文件系统（嵌入 FS 或测试用 MapFS）。
	assets fs.FS
}

// ServeHTTP 实现 SPA 的静态资源与回退逻辑。
func (h *spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 统一清洗路径：path.Clean 会消解 ..，再交给 fs.ValidPath 校验。
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "." {
		h.serveIndex(w, r)
		return
	}
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}

	if data, err := fs.ReadFile(h.assets, name); err == nil {
		h.serveAsset(w, r, name, data)
		return
	}

	// 无扩展名视为前端路由（如 /posts/1），回退 index.html。
	if path.Ext(name) == "" {
		h.serveIndex(w, r)
		return
	}
	http.NotFound(w, r)
}

// serveIndex 返回 index.html，禁止缓存以保证发版后立即生效。
func (h *spaHandler) serveIndex(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(h.assets, "index.html")
	if err != nil {
		http.Error(w, "frontend assets not found", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(data))
}

// serveAsset 返回真实静态文件并设置缓存策略。
func (h *spaHandler) serveAsset(w http.ResponseWriter, r *http.Request, name string, data []byte) {
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(name, "assets/") {
		// Vite 产物带内容哈希，可以长期强缓存。
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
