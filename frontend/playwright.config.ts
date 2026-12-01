// Playwright 端到端测试配置。
//
// 说明：
// 1. 自动启动 Vite 开发服务器（复用已启动实例），并连接本机 Go 后端；
// 2. 同时覆盖桌面端 1440x1024 与 iPhone 11；
// 3. 若沙箱内 Chromium 版本与 Playwright 内置版本不一致，可通过
//    PLAYWRIGHT_CHROMIUM_EXECUTABLE 指定浏览器可执行文件。
import { defineConfig, devices } from '@playwright/test'

const executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined

export default defineConfig({
  testDir: './tests/e2e',
  timeout: 30_000,
  expect: { timeout: 8_000 },
  fullyParallel: false,
  reporter: [['list']],
  use: {
    baseURL: 'http://127.0.0.1:5173',
    screenshot: 'only-on-failure',
    trace: 'retain-on-failure',
    launchOptions: executablePath ? { executablePath } : undefined,
  },
  projects: [
    {
      name: 'desktop',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 1024 } },
    },
    {
      name: 'mobile',
      // iPhone 设备描述符默认浏览器是 WebKit；本环境只具备 Chromium，显式覆盖。
      use: { ...devices['iPhone 11'], browserName: 'chromium' },
    },
  ],
  webServer: {
    command: 'npm run dev',
    url: 'http://127.0.0.1:5173',
    reuseExistingServer: true,
    timeout: 90_000,
  },
})
