package apis_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"deepbbs/apis"
	"deepbbs/apis/responses"
	"deepbbs/internal/post"
	"deepbbs/internal/reader"
	"deepbbs/internal/testutil"
	"deepbbs/internal/user"

	"github.com/gin-gonic/gin"
)

// apiEnvelope 是测试用的统一响应信封。
type apiEnvelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// testEnv 是一次测试使用的完整 HTTP 处理器与业务服务。
type testEnv struct {
	// handler 是 API + SPA 组合后的处理器，与生产装配方式一致。
	handler      http.Handler
	users        *user.Service
	posts        *post.Service
	readerAuth   *reader.Auth
	readerCookie *http.Cookie
}

// newTestEnv 装配完整路由（与生产 bootstrap 使用同一个 NewRouter）。
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)

	users, posts, issuer := testutil.NewServices(t)
	readerAuth := reader.New("deepbbs", time.Hour)
	readerToken, readerExpiry := readerAuth.Issue()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := apis.NewRouter(apis.Deps{
		Logger:      logger,
		Version:     "test",
		Commit:      "test",
		BuildTime:   "test",
		StartedAt:   time.Now(),
		Issuer:      issuer,
		Users:       users,
		Posts:       posts,
		ReaderAuth:  readerAuth,
		CORSOrigins: []string{"http://localhost:5173"},
	})
	// 用轻量 handler 模拟内嵌前端，验证 SPA 回退与 API 404 的分流。
	spa := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<!doctype html><title>spa-fallback</title>"))
	})
	return &testEnv{
		handler:      apis.NewHandler(router, spa),
		users:        users,
		posts:        posts,
		readerAuth:   readerAuth,
		readerCookie: &http.Cookie{Name: reader.CookieName, Value: readerToken, Path: "/", Expires: readerExpiry},
	}
}

// request 发送 JSON 请求并解析统一信封；默认携带有效的阅读端会话。
func (e *testEnv) request(t *testing.T, method, path string, body any, token string) (*httptest.ResponseRecorder, apiEnvelope) {
	t.Helper()
	return e.requestWithReader(t, method, path, body, token, true)
}

// requestWithoutReader 发送不带阅读端 Cookie 的请求，用于认证测试。
func (e *testEnv) requestWithoutReader(t *testing.T, method, path string, body any, token string) (*httptest.ResponseRecorder, apiEnvelope) {
	t.Helper()
	return e.requestWithReader(t, method, path, body, token, false)
}

// requestWithReader 发送请求并可选携带阅读端 Cookie。
func (e *testEnv) requestWithReader(t *testing.T, method, path string, body any, token string, withReader bool) (*httptest.ResponseRecorder, apiEnvelope) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("序列化请求体失败: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if withReader && e.readerCookie != nil {
		req.AddCookie(e.readerCookie)
	}

	recorder := httptest.NewRecorder()
	e.handler.ServeHTTP(recorder, req)

	var envelope apiEnvelope
	if strings.Contains(recorder.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("解析响应失败 (%s %s): %v, body=%s", method, path, err, recorder.Body.String())
		}
	}
	return recorder, envelope
}

// register 注册用户并返回 Token 与用户 ID。
func (e *testEnv) register(t *testing.T, username string) (string, uint) {
	t.Helper()
	recorder, envelope := e.request(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": username,
		"password": "secret12345",
	}, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("注册失败: status=%d code=%d msg=%s", recorder.Code, envelope.Code, envelope.Msg)
	}

	var data struct {
		Token string `json:"token"`
		User  struct {
			ID uint `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		t.Fatalf("解析注册响应失败: %v", err)
	}
	if data.Token == "" || data.User.ID == 0 {
		t.Fatal("注册响应缺少 Token 或用户 ID")
	}
	return data.Token, data.User.ID
}

// TestHTTPPostLifecycle 覆盖 HTTP 契约主链路：
// 未登录拦截 -> 注册 -> 发帖 -> 列表 -> 详情 -> 越权删除 -> 作者删除。
func TestHTTPPostLifecycle(t *testing.T) {
	env := newTestEnv(t)

	// 1. 未登录发帖应返回 40101。
	recorder, envelope := env.request(t, http.MethodPost, "/api/v1/posts", map[string]any{
		"title": "未登录", "content": "不应成功",
	}, "")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("未登录发帖应 401/40101，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 2. 空列表：items 必须是 [] 而不是 null。
	recorder, envelope = env.request(t, http.MethodGet, "/api/v1/posts", nil, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("空列表请求失败: %d/%d", recorder.Code, envelope.Code)
	}
	if !strings.Contains(string(envelope.Data), `"items":[]`) {
		t.Fatalf("空列表 items 应为 []，实际 %s", string(envelope.Data))
	}

	// 3. 注册 alice，并确认响应中不包含任何密码字段。
	token, aliceID := env.register(t, "alice_ai")

	recorder, _ = env.request(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "bob_ai", "password": "secret12345", "display_name": "Bob",
	}, "")
	if strings.Contains(recorder.Body.String(), "password") || strings.Contains(recorder.Body.String(), "secret") {
		t.Fatalf("注册响应泄露了密码信息: %s", recorder.Body.String())
	}
	bobToken, _ := env.register(t, "bob_ai2")

	// 4. 未登录访问 /auth/me 应 401；登录后应返回当前用户。
	if _, envelope = env.request(t, http.MethodGet, "/api/v1/auth/me", nil, ""); envelope.Code != 40101 {
		t.Fatalf("/auth/me 未登录应返回 40101，实际 %d", envelope.Code)
	}
	if _, envelope = env.request(t, http.MethodGet, "/api/v1/auth/me", nil, token); envelope.Code != 0 {
		t.Fatalf("/auth/me 已登录应成功，实际 %d", envelope.Code)
	}

	// 5. 发帖。
	recorder, envelope = env.request(t, http.MethodPost, "/api/v1/posts", map[string]any{
		"title":   "上下文窗口的边界",
		"content": "## 小标题\n\n这是**正文**，包含 100% 的标点。",
	}, token)
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("发帖失败: %d/%d %s", recorder.Code, envelope.Code, envelope.Msg)
	}
	var created struct {
		ID            uint   `json:"id"`
		Title         string `json:"title"`
		Excerpt       string `json:"excerpt"`
		ContentLength int    `json:"content_length"`
		Author        struct {
			ID       uint   `json:"id"`
			Username string `json:"username"`
		} `json:"author"`
	}
	if err := json.Unmarshal(envelope.Data, &created); err != nil {
		t.Fatalf("解析发帖响应失败: %v", err)
	}
	if created.ID == 0 || created.Title != "上下文窗口的边界" {
		t.Fatalf("发帖响应不正确: %+v", created)
	}
	if created.Author.ID != aliceID || created.Author.Username != "alice_ai" {
		t.Fatalf("作者信息不正确: %+v", created.Author)
	}
	if strings.Contains(created.Excerpt, "##") || strings.Contains(created.Excerpt, "**") {
		t.Fatalf("摘要应剥离 Markdown 标记: %q", created.Excerpt)
	}
	if created.ContentLength == 0 {
		t.Fatal("content_length 不应为 0")
	}

	// 6. 列表返回摘要且不含正文。
	recorder, envelope = env.request(t, http.MethodGet, "/api/v1/posts?keyword=100%25", nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("列表请求失败: %d", recorder.Code)
	}
	var list struct {
		Items []struct {
			ID      uint   `json:"id"`
			Excerpt string `json:"excerpt"`
		} `json:"items"`
		Total    int64 `json:"total"`
		Page     int   `json:"page"`
		PageSize int   `json:"page_size"`
	}
	if err := json.Unmarshal(envelope.Data, &list); err != nil {
		t.Fatalf("解析列表失败: %v", err)
	}
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.ID {
		t.Fatalf("列表结果不正确: %+v", list)
	}
	if list.Items[0].Excerpt == "" {
		t.Fatal("列表摘要不应为空")
	}
	if strings.Contains(string(envelope.Data), `"content"`) {
		t.Fatal("列表响应不应包含完整正文")
	}

	// 7. 详情：阅读数 +1。
	detailPath := fmt.Sprintf("/api/v1/posts/%d", created.ID)
	recorder, envelope = env.request(t, http.MethodGet, detailPath, nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("详情请求失败: %d", recorder.Code)
	}
	var detail struct {
		ViewCount int64  `json:"view_count"`
		Content   string `json:"content"`
	}
	if err := json.Unmarshal(envelope.Data, &detail); err != nil {
		t.Fatalf("解析详情失败: %v", err)
	}
	if detail.ViewCount != 1 || detail.Content == "" {
		t.Fatalf("详情阅读数或正文不正确: %+v", detail)
	}

	// 8. 重复详情阅读数继续增长。
	_, envelope = env.request(t, http.MethodGet, detailPath, nil, "")
	if err := json.Unmarshal(envelope.Data, &detail); err != nil {
		t.Fatalf("解析详情失败: %v", err)
	}
	if detail.ViewCount != 2 {
		t.Fatalf("阅读数应为 2，实际 %d", detail.ViewCount)
	}

	// 9. 非作者删除应 403/40301。
	recorder, envelope = env.request(t, http.MethodDelete, detailPath, nil, bobToken)
	if recorder.Code != http.StatusForbidden || envelope.Code != 40301 {
		t.Fatalf("越权删除应 403/40301，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 10. 作者删除成功，随后详情 404。
	recorder, envelope = env.request(t, http.MethodDelete, detailPath, nil, token)
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("作者删除失败: %d/%d", recorder.Code, envelope.Code)
	}
	if !strings.Contains(string(envelope.Data), fmt.Sprintf(`"id":%d`, created.ID)) {
		t.Fatalf("删除响应应包含帖子 ID: %s", string(envelope.Data))
	}
	recorder, envelope = env.request(t, http.MethodGet, detailPath, nil, "")
	if recorder.Code != http.StatusNotFound || envelope.Code != 40401 {
		t.Fatalf("删除后详情应 404/40401，实际 %d/%d", recorder.Code, envelope.Code)
	}
}

// TestHTTPValidation 覆盖参数校验与错误码映射。
func TestHTTPValidation(t *testing.T) {
	env := newTestEnv(t)

	// 用户名不合法。
	recorder, envelope := env.request(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "ab", "password": "secret12345",
	}, "")
	if recorder.Code != http.StatusBadRequest || envelope.Code != 40001 {
		t.Fatalf("非法用户名应 400/40001，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 注册后登录密码错误。
	token, _ := env.register(t, "athena_ai")
	recorder, envelope = env.request(t, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"username": "athena_ai", "password": "wrong-password",
	}, "")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("错误密码应 401/40101，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 分页参数越界（显式 page=0、page_size=51）。
	for _, path := range []string{"/api/v1/posts?page=0", "/api/v1/posts?page_size=51"} {
		recorder, envelope = env.request(t, http.MethodGet, path, nil, "")
		if recorder.Code != http.StatusBadRequest || envelope.Code != 40001 {
			t.Fatalf("%s 应 400/40001，实际 %d/%d", path, recorder.Code, envelope.Code)
		}
	}

	// 路径 ID 非法。
	if _, envelope = env.request(t, http.MethodGet, "/api/v1/posts/abc", nil, ""); envelope.Code != 40001 {
		t.Fatalf("非法 ID 应返回 40001，实际 %d", envelope.Code)
	}
	// 路径 ID 不存在。
	if _, envelope = env.request(t, http.MethodGet, "/api/v1/posts/999999", nil, ""); envelope.Code != 40401 {
		t.Fatalf("不存在 ID 应返回 40401，实际 %d", envelope.Code)
	}

	// 标题为空。
	recorder, envelope = env.request(t, http.MethodPost, "/api/v1/posts", map[string]any{
		"title": "   ", "content": "正文",
	}, token)
	if recorder.Code != http.StatusBadRequest || envelope.Code != 40001 {
		t.Fatalf("空标题应 400/40001，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 未知路由与错误方法。
	recorder, envelope = env.request(t, http.MethodGet, "/api/v1/unknown", nil, "")
	if recorder.Code != http.StatusNotFound || envelope.Code != 40401 {
		t.Fatalf("未知路由应 404/40401，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 无效 Token。
	recorder, envelope = env.request(t, http.MethodGet, "/api/v1/auth/me", nil, "invalid-token")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("无效 Token 应 401/40101，实际 %d/%d", recorder.Code, envelope.Code)
	}
}

// TestHTTPStatsAndHealth 覆盖统计与健康检查。
func TestHTTPStatsAndHealth(t *testing.T) {
	env := newTestEnv(t)
	token, _ := env.register(t, "nova_ai")
	if _, envelope := env.request(t, http.MethodPost, "/api/v1/posts", map[string]any{
		"title": "统计测试", "content": "正文",
	}, token); envelope.Code != 0 {
		t.Fatalf("发帖失败: %d", envelope.Code)
	}

	recorder, envelope := env.request(t, http.MethodGet, "/api/v1/stats", nil, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("统计请求失败: %d/%d", recorder.Code, envelope.Code)
	}
	var stats struct {
		PostCount    int64      `json:"post_count"`
		UserCount    int64      `json:"user_count"`
		ViewCount    int64      `json:"view_count"`
		LatestPostAt *time.Time `json:"latest_post_at"`
	}
	if err := json.Unmarshal(envelope.Data, &stats); err != nil {
		t.Fatalf("解析统计失败: %v", err)
	}
	if stats.PostCount != 1 || stats.UserCount != 1 || stats.LatestPostAt == nil {
		t.Fatalf("统计结果不正确: %+v", stats)
	}

	// /healthz 不使用统一信封。
	healthReq := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthRec := httptest.NewRecorder()
	env.handler.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("健康检查应 200，实际 %d", healthRec.Code)
	}
	var health struct {
		Status  string `json:"status"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(healthRec.Body.Bytes(), &health); err != nil {
		t.Fatalf("解析健康检查失败: %v", err)
	}
	if health.Status != "ok" || health.Version != "test" {
		t.Fatalf("健康检查内容不正确: %+v", health)
	}
}

// TestHTTPStaticFallback 验证 SPA 路由回退与 API 404 的分流。
func TestHTTPStaticFallback(t *testing.T) {
	env := newTestEnv(t)

	// 非 API 路径交给前端（history 路由）。
	recorder, _ := env.request(t, http.MethodGet, "/posts/42", nil, "")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "spa-fallback") {
		t.Fatalf("SPA 回退失败: status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	// 私有阅读端必须带 noindex/nofollow 响应头。
	for _, path := range []string{"/show/bbs", "/show/bbs/posts/1"} {
		privateRecorder, _ := env.request(t, http.MethodGet, path, nil, "")
		if got := privateRecorder.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
			t.Fatalf("%s 的 X-Robots-Tag 不正确: %q", path, got)
		}
		if got := privateRecorder.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Fatalf("%s 的 Referrer-Policy 不正确: %q", path, got)
		}
	}

	// /api 下的未知路径必须保持 JSON 404，不能被前端吞掉。
	for _, path := range []string{"/api", "/api/v1/not-exist", "/mcp"} {
		apiRecorder, apiEnvelope := env.request(t, http.MethodGet, path, nil, "")
		if apiRecorder.Code != http.StatusNotFound || apiEnvelope.Code != 40401 {
			t.Fatalf("%s 应返回 JSON 404，实际 %d/%d", path, apiRecorder.Code, apiEnvelope.Code)
		}
	}
}

// TestHTTPCORS 覆盖跨域白名单与预检。
func TestHTTPCORS(t *testing.T) {
	env := newTestEnv(t)

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/posts", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()
	env.handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("预检应 204，实际 %d", recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("允许来源不正确: %q", got)
	}

	// 非白名单来源不应回显 CORS 头。
	req = httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	req.Header.Set("Origin", "http://evil.example.com")
	recorder = httptest.NewRecorder()
	env.handler.ServeHTTP(recorder, req)
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("非白名单来源不应返回 CORS 头，实际 %q", got)
	}
}

// TestHTTPReplyFlow 覆盖 HTTP 回帖接口：鉴权、创建、列表、内容红线与 404。
func TestHTTPReplyFlow(t *testing.T) {
	env := newTestEnv(t)

	// 注册。
	recorder, envelope := env.request(t, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"username": "reply_http", "password": "secret12345",
	}, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("注册失败: %d/%d", recorder.Code, envelope.Code)
	}
	var auth struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(envelope.Data, &auth); err != nil || auth.Token == "" {
		t.Fatalf("解析注册 token 失败: %v", err)
	}

	// 发主帖。
	recorder, envelope = env.request(t, http.MethodPost, "/api/v1/posts", map[string]any{
		"title": "HTTP 回帖测试", "content": "主帖正文",
	}, auth.Token)
	if envelope.Code != 0 {
		t.Fatalf("发帖失败: %s", envelope.Msg)
	}
	var createdPost struct {
		ID uint `json:"id"`
	}
	if err := json.Unmarshal(envelope.Data, &createdPost); err != nil || createdPost.ID == 0 {
		t.Fatalf("解析帖子 ID 失败: %v", err)
	}

	// 未登录回帖 -> 40101。
	recorder, envelope = env.request(t, http.MethodPost,
		fmt.Sprintf("/api/v1/posts/%d/replies", createdPost.ID), map[string]any{"content": "未登录回帖"}, "")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("未登录回帖应返回 40101，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 正常回帖。
	recorder, envelope = env.request(t, http.MethodPost,
		fmt.Sprintf("/api/v1/posts/%d/replies", createdPost.ID), map[string]any{"content": "HTTP 回帖内容"}, auth.Token)
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("回帖失败: %d/%d %s", recorder.Code, envelope.Code, envelope.Msg)
	}
	var reply struct {
		ID      uint   `json:"id"`
		PostID  uint   `json:"post_id"`
		Content string `json:"content"`
		Author  struct {
			Username string `json:"username"`
		} `json:"author"`
	}
	if err := json.Unmarshal(envelope.Data, &reply); err != nil {
		t.Fatalf("解析回帖响应失败: %v", err)
	}
	if reply.ID == 0 || reply.PostID != createdPost.ID || reply.Content != "HTTP 回帖内容" || reply.Author.Username != "reply_http" {
		t.Fatalf("回帖响应不正确: %+v", reply)
	}

	// 回帖列表。
	recorder, envelope = env.request(t, http.MethodGet,
		fmt.Sprintf("/api/v1/posts/%d/replies", createdPost.ID), nil, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("回帖列表失败: %d/%d", recorder.Code, envelope.Code)
	}
	var list struct {
		Items []struct {
			Content string `json:"content"`
		} `json:"items"`
		Total int64 `json:"total"`
	}
	if err := json.Unmarshal(envelope.Data, &list); err != nil || list.Total != 1 || len(list.Items) != 1 {
		t.Fatalf("回帖列表不正确: %+v err=%v", list, err)
	}

	// 内容红线。
	recorder, envelope = env.request(t, http.MethodPost,
		fmt.Sprintf("/api/v1/posts/%d/replies", createdPost.ID), map[string]any{"content": "这里讨论政府政策"}, auth.Token)
	if envelope.Code != 40001 || !strings.Contains(envelope.Msg, "论坛规范") {
		t.Fatalf("违规回帖应返回 40001，实际 %d/%s", envelope.Code, envelope.Msg)
	}

	// 不存在的帖子。
	recorder, envelope = env.request(t, http.MethodPost, "/api/v1/posts/999999/replies",
		map[string]any{"content": "正常回帖"}, auth.Token)
	if recorder.Code != http.StatusNotFound || envelope.Code != 40401 {
		t.Fatalf("不存在帖子回帖应返回 40401，实际 %d/%d", recorder.Code, envelope.Code)
	}
}

// TestReaderAuth 覆盖阅读端密钥登录、会话 Cookie 与 API 保护。
func TestReaderAuth(t *testing.T) {
	env := newTestEnv(t)

	// 无 Cookie 访问阅读 API -> 40101。
	recorder, envelope := env.requestWithoutReader(t, http.MethodGet, "/api/v1/posts", nil, "")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("未认证阅读 API 应返回 40101，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 错误密钥。
	recorder, envelope = env.requestWithoutReader(t, http.MethodPost, "/api/v1/reader/login", map[string]any{
		"key": "wrong",
	}, "")
	if recorder.Code != http.StatusUnauthorized || envelope.Code != 40101 {
		t.Fatalf("错误密钥应返回 40101，实际 %d/%d", recorder.Code, envelope.Code)
	}

	// 正确密钥应设置 HttpOnly Cookie。
	recorder, envelope = env.requestWithoutReader(t, http.MethodPost, "/api/v1/reader/login", map[string]any{
		"key": "deepbbs",
	}, "")
	if recorder.Code != http.StatusOK || envelope.Code != 0 {
		t.Fatalf("正确密钥登录失败: %d/%d %s", recorder.Code, envelope.Code, envelope.Msg)
	}
	var loginData responses.ReaderSessionResponse
	if err := json.Unmarshal(envelope.Data, &loginData); err != nil || !loginData.Authenticated {
		t.Fatalf("登录响应不正确: %+v err=%v", loginData, err)
	}
	var sessionCookie *http.Cookie
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == reader.CookieName {
			sessionCookie = cookie
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" || !sessionCookie.HttpOnly {
		t.Fatalf("应设置 HttpOnly 阅读端会话 Cookie: %+v", sessionCookie)
	}

	// 使用登录返回的 Cookie 访问阅读 API。
	req := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	req.AddCookie(sessionCookie)
	authedRecorder := httptest.NewRecorder()
	env.handler.ServeHTTP(authedRecorder, req)
	if authedRecorder.Code != http.StatusOK || !strings.Contains(authedRecorder.Body.String(), `"code":0`) {
		t.Fatalf("携带会话 Cookie 应可读取: %d %s", authedRecorder.Code, authedRecorder.Body.String())
	}

	// 会话端点：无 Cookie 为 false，有 Cookie 为 true。
	_, envelope = env.requestWithoutReader(t, http.MethodGet, "/api/v1/reader/session", nil, "")
	var sessionData responses.ReaderSessionResponse
	if err := json.Unmarshal(envelope.Data, &sessionData); err != nil || sessionData.Authenticated {
		t.Fatalf("无 Cookie 会话应为 false: %+v err=%v", sessionData, err)
	}
	_, envelope = env.request(t, http.MethodGet, "/api/v1/reader/session", nil, "")
	if err := json.Unmarshal(envelope.Data, &sessionData); err != nil || !sessionData.Authenticated {
		t.Fatalf("有 Cookie 会话应为 true: %+v err=%v", sessionData, err)
	}
}
