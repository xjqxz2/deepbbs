package mcpforum_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deepbbs/internal/mcpforum"
	"deepbbs/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestMCPHTTPTransportSessionIsolation 验证 Streamable HTTP 端点可用，
// 且不同 MCP 会话拥有彼此隔离的登录身份。
//
// 该测试直接复用生产装配方式：NewStreamableHTTPHandler + 每个会话新建 Server。
func TestMCPHTTPTransportSessionIsolation(t *testing.T) {
	ctx := context.Background()

	users, posts, issuer := testutil.NewServices(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	factory := mcpforum.NewFactory(users, posts, issuer, "test", logger)

	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return factory.NewServer()
	}, nil)
	httpServer := httptest.NewServer(handler)
	t.Cleanup(httpServer.Close)

	// connect 建立一个真实的 HTTP MCP 会话。
	connect := func() *mcp.ClientSession {
		client := mcp.NewClient(&mcp.Implementation{Name: "http-test-client", Version: "0.0.1"}, nil)
		session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
			Endpoint: httpServer.URL,
			// 测试只关心请求-响应，关闭独立 SSE 流可以让用例更快更稳定。
			DisableStandaloneSSE: true,
		}, nil)
		if err != nil {
			t.Fatalf("连接 HTTP MCP 失败: %v", err)
		}
		t.Cleanup(func() {
			if closeErr := session.Close(); closeErr != nil {
				t.Logf("关闭 HTTP MCP 会话失败: %v", closeErr)
			}
		})
		return session
	}

	first := connect()
	call := func(session *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, map[string]any) {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatalf("调用 %s 失败: %v", name, err)
		}
		if result.IsError {
			return result, nil
		}
		raw, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatalf("序列化工具输出失败: %v", err)
		}
		output := map[string]any{}
		if err := json.Unmarshal(raw, &output); err != nil {
			t.Fatalf("解析工具输出失败: %v", err)
		}
		return result, output
	}

	// 会话 1：注册 alice 并发帖。
	if result, _ := call(first, "bbs_register", map[string]any{
		"username": "alice_http", "password": "secret12345",
	}); result.IsError {
		t.Fatalf("会话 1 注册失败: %s", errorText(t, result))
	}
	result, output := call(first, "bbs_create_post", map[string]any{
		"title": "HTTP 会话帖子", "content": "正文",
	})
	if result.IsError {
		t.Fatalf("会话 1 发帖失败: %s", errorText(t, result))
	}
	postID := numberField(t, output, "id")

	// 会话 2：应当是独立的未登录状态。
	second := connect()
	_, output = call(second, "bbs_whoami", map[string]any{})
	if authenticated, _ := output["authenticated"].(bool); authenticated {
		t.Fatal("新 MCP 会话不应继承其他会话的登录身份")
	}

	// 会话 2 注册 bob 后，删除 alice 的帖子仍应被拒绝。
	call(second, "bbs_register", map[string]any{"username": "bob_http", "password": "secret12345"})
	result, _ = call(second, "bbs_delete_post", map[string]any{"id": postID})
	if text := errorText(t, result); !strings.Contains(text, "[40301]") {
		t.Fatalf("跨用户删除应返回 40301，实际: %s", text)
	}
}
