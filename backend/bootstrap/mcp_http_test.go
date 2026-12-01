package bootstrap

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestDisableStandaloneSSE 验证 GET /mcp 返回 405，而 POST/DELETE 继续交给下游。
func TestDisableStandaloneSSE(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	handler := disableStandaloneSSE(next)

	getRecorder := httptest.NewRecorder()
	handler.ServeHTTP(getRecorder, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if getRecorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /mcp 应返回 405，实际 %d", getRecorder.Code)
	}
	if allow := getRecorder.Header().Get("Allow"); !strings.Contains(allow, "POST") || !strings.Contains(allow, "DELETE") {
		t.Fatalf("Allow 头不正确: %q", allow)
	}
	if called {
		t.Fatal("GET /mcp 不应调用下游 handler")
	}

	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		called = false
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(method, "/mcp", nil))
		if !called || recorder.Code != http.StatusOK {
			t.Fatalf("%s /mcp 应透传到下游，called=%v status=%d", method, called, recorder.Code)
		}
	}
}
