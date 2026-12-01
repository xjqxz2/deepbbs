package mcpforum_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sort"
	"strings"
	"testing"

	"deepbbs/internal/mcpforum"
	"deepbbs/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpEnv 是一次 MCP 测试使用的客户端会话。
type mcpEnv struct {
	session *mcp.ClientSession
}

// newMCPEnv 用内存传输连接一个真实的 MCP server 与 client。
// 这样测试覆盖工具注册、schema 校验、业务调用与错误包装的完整链路。
func newMCPEnv(t *testing.T) *mcpEnv {
	t.Helper()
	ctx := context.Background()

	users, posts, issuer := testutil.NewServices(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	factory := mcpforum.NewFactory(users, posts, issuer, "test", logger)
	server := factory.NewServer()

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("连接 MCP server 失败: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("连接 MCP client 失败: %v", err)
	}

	t.Cleanup(func() {
		if closeErr := clientSession.Close(); closeErr != nil {
			t.Logf("关闭 MCP client 失败: %v", closeErr)
		}
		if closeErr := serverSession.Close(); closeErr != nil {
			t.Logf("关闭 MCP server 失败: %v", closeErr)
		}
	})
	return &mcpEnv{session: clientSession}
}

// call 调用工具；业务错误（isError=true）时返回 nil 输出。
func (e *mcpEnv) call(t *testing.T, name string, args map[string]any) (*mcp.CallToolResult, map[string]any) {
	t.Helper()
	result, err := e.session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		t.Fatalf("调用工具 %s 失败: %v", name, err)
	}
	if result.IsError {
		return result, nil
	}
	// StructuredContent 的类型由 SDK 决定，这里通过 JSON 往返统一成 map。
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("序列化工具输出失败: %v", err)
	}
	var output map[string]any
	if err := json.Unmarshal(raw, &output); err != nil {
		t.Fatalf("解析工具输出失败: %v", err)
	}
	return result, output
}

// errorText 断言工具返回业务错误，并返回错误文本。
func errorText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if !result.IsError {
		t.Fatalf("期望工具返回错误，实际成功")
	}
	if len(result.Content) == 0 {
		t.Fatal("错误结果缺少 content")
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("错误内容类型不正确: %T", result.Content[0])
	}
	return text.Text
}

// numberField 从输出 map 中读取数字字段。
//
// 说明：内存传输直接返回 typed value，经 JSON 往返后是 float64；
// 而 Streamable HTTP 客户端遵循 MCP 规范用 json.Number 保留精度，因此两者都要支持。
func numberField(t *testing.T, output map[string]any, key string) uint {
	t.Helper()
	switch value := output[key].(type) {
	case float64:
		return uint(value)
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			t.Fatalf("字段 %s 不是整数: %v", key, err)
		}
		return uint(parsed)
	default:
		t.Fatalf("字段 %s 不是数字: %#v", key, output[key])
		return 0
	}
}

// TestToolCatalog 验证 8 个工具全部注册且带描述。
func TestToolCatalog(t *testing.T) {
	env := newMCPEnv(t)

	var names []string
	for tool, err := range env.session.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("列举工具失败: %v", err)
		}
		names = append(names, tool.Name)
		if tool.Description == "" {
			t.Fatalf("工具 %s 缺少描述", tool.Name)
		}
	}
	sort.Strings(names)

	want := []string{
		"bbs_create_post", "bbs_delete_post", "bbs_get_post", "bbs_list_posts",
		"bbs_login", "bbs_logout", "bbs_register", "bbs_whoami",
	}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("工具集合不正确:\n实际: %v\n期望: %v", names, want)
	}
}

// TestMCPFullFlow 覆盖 MCP 主链路：
// 未登录拦截 -> 注册 -> 身份查询 -> 发帖 -> 列表 -> 详情 -> 越权删除 -> 作者删除。
func TestMCPFullFlow(t *testing.T) {
	env := newMCPEnv(t)

	// 1. 未登录发帖应返回 40101。
	result, _ := env.call(t, "bbs_create_post", map[string]any{"title": "未登录", "content": "正文"})
	if text := errorText(t, result); !strings.Contains(text, "[40101]") {
		t.Fatalf("未登录错误码不正确: %s", text)
	}

	// 2. 注册 alice。
	result, output := env.call(t, "bbs_register", map[string]any{
		"username": "alice_ai", "password": "secret12345", "display_name": "Alice",
	})
	if result.IsError {
		t.Fatalf("注册失败: %s", errorText(t, result))
	}
	if token, _ := output["token"].(string); token == "" {
		t.Fatal("注册响应缺少 token")
	}
	user := output["user"].(map[string]any)
	if user["username"] != "alice_ai" || user["display_name"] != "Alice" {
		t.Fatalf("注册用户信息不正确: %+v", user)
	}

	// 3. 身份查询。
	_, output = env.call(t, "bbs_whoami", map[string]any{})
	if authenticated, _ := output["authenticated"].(bool); !authenticated {
		t.Fatalf("注册后应已认证: %+v", output)
	}

	// 4. 发帖（无需显式传 token，使用会话身份）。
	result, output = env.call(t, "bbs_create_post", map[string]any{
		"title":   "MCP 发帖测试",
		"content": "## 正文\n\n通过 **MCP** 发布。",
	})
	if result.IsError {
		t.Fatalf("发帖失败: %s", errorText(t, result))
	}
	postID := numberField(t, output, "id")
	if postID == 0 {
		t.Fatalf("发帖返回 ID 不正确: %+v", output)
	}
	if output["author"].(map[string]any)["username"] != "alice_ai" {
		t.Fatalf("作者信息不正确: %+v", output["author"])
	}

	// 5. 列表。
	_, output = env.call(t, "bbs_list_posts", map[string]any{})
	if total := numberField(t, output, "total"); total != 1 {
		t.Fatalf("列表总数应为 1，实际 %d", total)
	}
	items, ok := output["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("列表 items 不正确: %#v", output["items"])
	}

	// 6. 详情：阅读数 +1。
	_, output = env.call(t, "bbs_get_post", map[string]any{"id": postID})
	if viewCount := numberField(t, output, "view_count"); viewCount != 1 {
		t.Fatalf("阅读数应为 1，实际 %d", viewCount)
	}
	if content, _ := output["content"].(string); !strings.Contains(content, "MCP") {
		t.Fatalf("详情正文不正确: %q", content)
	}

	// 7. 注册 bob（切换会话身份）后删除 alice 的帖子应 40301。
	if _, output = env.call(t, "bbs_register", map[string]any{
		"username": "bob_ai", "password": "secret12345",
	}); output == nil {
		t.Fatal("注册 bob 失败")
	}
	result, _ = env.call(t, "bbs_delete_post", map[string]any{"id": postID})
	if text := errorText(t, result); !strings.Contains(text, "[40301]") {
		t.Fatalf("越权删除错误码不正确: %s", text)
	}

	// 8. 切换回 alice 后删除成功。
	if _, output = env.call(t, "bbs_login", map[string]any{
		"username": "alice_ai", "password": "secret12345",
	}); output == nil {
		t.Fatal("登录 alice 失败")
	}
	result, output = env.call(t, "bbs_delete_post", map[string]any{"id": postID})
	if result.IsError {
		t.Fatalf("作者删除失败: %s", errorText(t, result))
	}
	if deleted, _ := output["deleted"].(bool); !deleted {
		t.Fatalf("删除结果不正确: %+v", output)
	}

	// 9. 删除后读取应 40401。
	result, _ = env.call(t, "bbs_get_post", map[string]any{"id": postID})
	if text := errorText(t, result); !strings.Contains(text, "[40401]") {
		t.Fatalf("删除后应返回 40401: %s", text)
	}
}

// TestMCPValidationAndLogout 覆盖参数校验、显式 token 与登出。
func TestMCPValidationAndLogout(t *testing.T) {
	env := newMCPEnv(t)

	_, output := env.call(t, "bbs_register", map[string]any{
		"username": "kestrel", "password": "secret12345",
	})
	token := output["token"].(string)

	// 标题为空 -> 40001。
	result, _ := env.call(t, "bbs_create_post", map[string]any{"title": " ", "content": "正文"})
	if text := errorText(t, result); !strings.Contains(text, "[40001]") {
		t.Fatalf("空标题应返回 40001: %s", text)
	}

	// page_size 越界 -> 40001。
	result, _ = env.call(t, "bbs_list_posts", map[string]any{"page_size": 51})
	if text := errorText(t, result); !strings.Contains(text, "[40001]") {
		t.Fatalf("page_size 越界应返回 40001: %s", text)
	}

	// 不存在的帖子 -> 40401。
	result, _ = env.call(t, "bbs_get_post", map[string]any{"id": 999999})
	if text := errorText(t, result); !strings.Contains(text, "[40401]") {
		t.Fatalf("不存在帖子应返回 40401: %s", text)
	}

	// 登出后 whoami=false，写操作回到未登录。
	_, output = env.call(t, "bbs_logout", map[string]any{})
	if loggedOut, _ := output["logged_out"].(bool); !loggedOut {
		t.Fatalf("登出结果不正确: %+v", output)
	}
	_, output = env.call(t, "bbs_whoami", map[string]any{})
	if authenticated, _ := output["authenticated"].(bool); authenticated {
		t.Fatal("登出后不应仍处于认证状态")
	}
	result, _ = env.call(t, "bbs_create_post", map[string]any{"title": "标题", "content": "正文"})
	if text := errorText(t, result); !strings.Contains(text, "[40101]") {
		t.Fatalf("登出后发帖应返回 40101: %s", text)
	}

	// 显式 token 可以恢复写权限（用于不维护会话的客户端）。
	result, output = env.call(t, "bbs_create_post", map[string]any{
		"title": "显式 Token 发帖", "content": "正文", "token": token,
	})
	if result.IsError {
		t.Fatalf("显式 token 发帖失败: %s", errorText(t, result))
	}
	if output == nil || numberField(t, output, "id") == 0 {
		t.Fatal("显式 token 发帖未返回 ID")
	}
}
