// Vite 构建与开发服务器配置。
//
// 设计要点：
// 1. 开发环境把 /api 与 /mcp 代理到 Go 后端，避免浏览器跨域；
// 2. 端口由 VITE_DEV_PORT 控制，需与后端 CORS 白名单保持一致；
// 3. 所有 VITE_ 前缀变量才会注入客户端，敏感信息一律不得写入。
import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { loadEnv, type UserConfig } from 'vite'

// projectRoot 是 frontend 目录（本文件位于 frontend/config/）。
const projectRoot = fileURLToPath(new URL('..', import.meta.url))

/**
 * createAppConfig 生成 Vite 配置。
 *
 * @param mode Vite 模式（development / production / test）。
 * @returns 合并后的 Vite 用户配置。
 */
export function createAppConfig(mode: string): UserConfig {
  const env = loadEnv(mode, projectRoot, 'VITE_')
  // 后端地址默认本机 8080，可通过 .env.development 覆盖。
  const proxyTarget = env.VITE_API_PROXY_TARGET || 'http://127.0.0.1:8080'
  const devPort = Number(env.VITE_DEV_PORT || 5173)

  return {
    root: projectRoot,
    plugins: [vue()],
    resolve: {
      alias: {
        // 全项目统一使用 @ 指向 src，避免层级较深时出现大量 ../../。
        '@': fileURLToPath(new URL('../src', import.meta.url)),
      },
    },
    server: {
      host: '127.0.0.1',
      port: devPort,
      // 端口被占用时直接失败，避免 Playwright 连到错误实例。
      strictPort: true,
      proxy: {
        '/api': { target: proxyTarget, changeOrigin: true },
        // MCP 端点用于调试，浏览器不会直接调用，但代理后便于本地联调。
        '/mcp': { target: proxyTarget, changeOrigin: true },
      },
    },
    build: {
      outDir: 'dist',
      sourcemap: false,
      // antd vendor 分块约 504KB（gzip 155KB），属于可接受范围；
      // 阈值仅用于提示，不应为了消除提示而牺牲缓存稳定性。
      chunkSizeWarningLimit: 600,
      // 拆出稳定依赖，避免业务代码更新导致整包缓存失效。
      rollupOptions: {
        output: {
          manualChunks: {
            'vendor-vue': ['vue', 'vue-router', 'pinia'],
            'vendor-antd': ['ant-design-vue', '@ant-design/icons-vue'],
            'vendor-markdown': ['markdown-it', 'dompurify'],
          },
        },
      },
    },
  }
}
