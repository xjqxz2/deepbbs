package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// newTestHandler 构造一个最小前端产物，覆盖 index、带哈希资源与缺失资源。
func newTestHandler() http.Handler {
	return Handler(fstest.MapFS{
		"index.html":        &fstest.MapFile{Data: []byte("<!doctype html><title>DeepBBS</title>")},
		"assets/app-abc.js": &fstest.MapFile{Data: []byte("console.log('app')")},
		"favicon.svg":       &fstest.MapFile{Data: []byte("<svg></svg>")},
	})
}

// do 执行一次请求并返回响应记录器。
func do(handler http.Handler, method, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
	return recorder
}

// TestHandlerServesIndexAndSPAFallback 验证根路径与前端 history 路由都返回 index.html。
func TestHandlerServesIndexAndSPAFallback(t *testing.T) {
	handler := newTestHandler()

	for _, target := range []string{"/", "/posts/42", "/posts/42/"} {
		recorder := do(handler, http.MethodGet, target)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s 应返回 200，实际 %d", target, recorder.Code)
		}
		if !strings.Contains(recorder.Body.String(), "DeepBBS") {
			t.Fatalf("%s 应返回 index.html，实际 %q", target, recorder.Body.String())
		}
		if got := recorder.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("%s 的 Cache-Control 应为 no-cache，实际 %q", target, got)
		}
		if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "text/html") {
			t.Fatalf("%s 的 Content-Type 不正确: %q", target, contentType)
		}
	}
}

// TestHandlerServesHashedAsset 验证带哈希资源使用长期强缓存。
func TestHandlerServesHashedAsset(t *testing.T) {
	recorder := do(newTestHandler(), http.MethodGet, "/assets/app-abc.js")
	if recorder.Code != http.StatusOK {
		t.Fatalf("静态资源应返回 200，实际 %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "console.log") {
		t.Fatalf("静态资源内容不正确: %q", recorder.Body.String())
	}
	if got := recorder.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("assets 缓存策略不正确: %q", got)
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "javascript") {
		t.Fatalf("JS Content-Type 不正确: %q", contentType)
	}
}

// TestHandlerReturns404ForMissingAsset 验证缺失的带扩展名资源不会被 index.html 冒充。
func TestHandlerReturns404ForMissingAsset(t *testing.T) {
	for _, target := range []string{"/assets/missing.js", "/favicon.ico"} {
		recorder := do(newTestHandler(), http.MethodGet, target)
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("%s 应返回 404，实际 %d", target, recorder.Code)
		}
	}
}

// TestHandlerSupportsHeadAndRejectsPost 验证 HEAD 无响应体、POST 返回 405。
func TestHandlerSupportsHeadAndRejectsPost(t *testing.T) {
	handler := newTestHandler()

	head := do(handler, http.MethodHead, "/assets/app-abc.js")
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD 应返回 200 且无 body，实际 %d/%d", head.Code, head.Body.Len())
	}

	post := do(handler, http.MethodPost, "/posts")
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST 应返回 405，实际 %d", post.Code)
	}
	if allow := post.Header().Get("Allow"); allow != "GET, HEAD" {
		t.Fatalf("Allow 头不正确: %q", allow)
	}
}

// TestHandlerRejectsTraversal 验证路径穿越不会读取到文件系统之外的内容。
func TestHandlerRejectsTraversal(t *testing.T) {
	recorder := do(newTestHandler(), http.MethodGet, "/../secret.txt")
	if recorder.Code == http.StatusOK && strings.Contains(recorder.Body.String(), "secret") {
		t.Fatalf("路径穿越不应读取外部文件: %q", recorder.Body.String())
	}
}
