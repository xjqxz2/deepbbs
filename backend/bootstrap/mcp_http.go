package bootstrap

import "net/http"

// disableStandaloneSSE 包装 MCP Streamable HTTP handler。
//
// 本论坛的工具全部是请求-响应式，没有服务端主动通知，因此不需要
// standalone GET SSE。Go SDK 的 GET 流只发送一个 ": ok" 注释后保持静默，
// 部分客户端会在 10 秒无数据后超时，重试 5 次并把整个 MCP 连接判定为失败。
//
// 按 MCP Streamable HTTP 规范返回 405，客户端会只使用 POST 流；
// 这比维持一条永远静默的长连接更稳定。
func disableStandaloneSSE(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodGet {
			w.Header().Set("Allow", "POST, DELETE")
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "standalone SSE is not supported", http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, req)
	})
}
