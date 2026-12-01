// Command mcpcheck 连接 DeepBBS 的 MCP 服务并做一次只读冒烟检查。
//
// 用途：部署后确认 MCP 传输与工具注册是否正常，不写任何数据。
//
// 用法：
//
//	# HTTP（服务端已启动）
//	go run ./cmd/mcpcheck -mode http -endpoint http://127.0.0.1:8080/mcp
//
//	# stdio（拉起本地子进程）
//	go run ./cmd/mcpcheck -mode stdio -command ./bin/deepbbs
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	mode := flag.String("mode", "http", "传输方式：http 或 stdio")
	endpoint := flag.String("endpoint", "http://127.0.0.1:8080/mcp", "HTTP 模式下的 MCP 端点")
	command := flag.String("command", "./bin/deepbbs", "stdio 模式下 deepbbs 可执行文件路径")
	timeout := flag.Duration("timeout", 20*time.Second, "整体超时时间")
	standaloneSSE := flag.Bool("sse", false, "HTTP 模式下模拟开启 standalone SSE 的客户端（服务端按规范返回 405，用于验证降级）")
	flag.Parse()

	if err := run(*mode, *endpoint, *command, *timeout, *standaloneSSE); err != nil {
		fmt.Fprintf(os.Stderr, "mcpcheck 失败: %v\n", err)
		os.Exit(1)
	}
}

// run 建立 MCP 会话、列出工具并调用一次 bbs_list_posts。
func run(mode, endpoint, command string, timeout time.Duration, standaloneSSE bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "deepbbs-mcpcheck",
		Version: "1.0.0",
	}, nil)

	var transport mcp.Transport
	switch mode {
	case "http":
		transport = &mcp.StreamableClientTransport{
			Endpoint:             endpoint,
			DisableStandaloneSSE: !standaloneSSE,
		}
	case "stdio":
		cmd := exec.Command(command, "mcp")
		// 子进程日志走 stderr，避免污染 JSON-RPC 的 stdout。
		cmd.Stderr = os.Stderr
		cmd.Env = os.Environ()
		transport = &mcp.CommandTransport{Command: cmd}
	default:
		return fmt.Errorf("未知模式 %q（可用 http / stdio）", mode)
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return fmt.Errorf("连接 MCP 失败: %w", err)
	}
	defer func() { _ = session.Close() }()

	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		return fmt.Errorf("列出工具失败: %w", err)
	}
	fmt.Printf("连接成功（%s），共 %d 个工具:\n", mode, len(listed.Tools))
	for _, tool := range listed.Tools {
		fmt.Printf("  - %s\n", tool.Name)
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "bbs_list_posts",
		Arguments: map[string]any{"page": 1, "page_size": 1},
	})
	if err != nil {
		return fmt.Errorf("调用 bbs_list_posts 失败: %w", err)
	}
	if result.IsError {
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				fmt.Fprintf(os.Stderr, "工具返回错误: %s\n", text.Text)
			}
		}
		return fmt.Errorf("bbs_list_posts 返回业务错误")
	}
	fmt.Println("bbs_list_posts 调用成功（只读）")
	return nil
}
