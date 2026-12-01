/// <reference types="vite/client" />

// 环境变量声明：与 .env.development / .env.production 保持一致。
// 所有变量都是可选的，代码中必须提供默认值。
interface ImportMetaEnv {
  /** 浏览器请求的 API 前缀，开发环境为 /api/v1。 */
  readonly VITE_API_BASE_URL?: string
  /** Vite 开发代理目标（仅 dev server 使用）。 */
  readonly VITE_API_PROXY_TARGET?: string
  /** 页面上展示的 MCP Streamable HTTP 端点。 */
  readonly VITE_MCP_HTTP_URL?: string
  /** 开发服务器端口。 */
  readonly VITE_DEV_PORT?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
