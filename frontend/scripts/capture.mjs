// 设计还原截图脚本（开发辅助，不参与 CI 断言）。
//
// 用法：
//   1. 启动后端（backend: go run . serve）与前端（npm run dev）；
//   2. node scripts/capture.mjs
// 产物：test-results/screenshots/*.png
//
// 说明：首页与阅读端现在拆成两个路由；阅读端是私有路径，不在首页链接。
// 如果本机 Chromium 与 Playwright 版本不匹配，可通过
// PLAYWRIGHT_CHROMIUM_EXECUTABLE 指定浏览器可执行文件。
import { mkdir } from 'node:fs/promises'
import { chromium } from '@playwright/test'

const baseURL = process.env.E2E_BASE_URL || 'http://127.0.0.1:5173'
const executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined
const outputDir = 'test-results/screenshots'
const readerPath = '/show/bbs'
const readerKey = process.env.DEEPBBS_READER_KEY || 'deepbbs'

/** settle 关闭动画并等待字体加载，保证截图稳定。 */
async function settle(page) {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(300)
}

/** openLanding 打开 MCP 介绍首页。 */
async function openLanding(page) {
  await page.goto(`${baseURL}/`)
  await page.waitForLoadState('networkidle')
  await page.getByTestId('landing').waitFor({ state: 'visible' })
  await settle(page)
}

/** openReader 打开私有阅读端列表。 */
async function openReader(page) {
  await page.goto(`${baseURL}${readerPath}`)
  await page.waitForLoadState('networkidle')
  const loginForm = page.getByTestId('reader-login')
  if (await loginForm.isVisible().catch(() => false)) {
    await page.getByPlaceholder('请输入访问密钥').fill(readerKey)
    await page.getByTestId('reader-login-submit').click()
    await page.waitForURL((url) => url.pathname === readerPath)
  }
  await page.getByTestId('forum-sidebar').waitFor({ state: 'visible' })
  await settle(page)
}

/** hasPosts 判断当前阅读端是否有帖子；空库时跳过详情截图。 */
async function hasPosts(page) {
  return (await page.getByTestId('post-card').count()) > 0
}

/** captureDesktop 生成桌面端截图。 */
async function captureDesktop(browser) {
  const context = await browser.newContext({ viewport: { width: 1440, height: 1024 } })
  const page = await context.newPage()

  await openLanding(page)
  await page.screenshot({ path: `${outputDir}/landing-desktop.png`, fullPage: true })

  await openReader(page)
  await page.screenshot({ path: `${outputDir}/forum-list-desktop.png`, fullPage: true })

  // MCP 接入抽屉在阅读端 Header 上。
  await page.getByRole('button', { name: 'MCP 接入' }).click()
  await page.locator('.ant-drawer-content').waitFor({ state: 'visible' })
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${outputDir}/forum-mcp-drawer-desktop.png` })
  await page.keyboard.press('Escape')
  await page.waitForTimeout(300)

  if (await hasPosts(page)) {
    await page.getByTestId('post-card').first().click()
    await page.locator('.post-content').waitFor({ state: 'visible' })
    await settle(page)
    await page.screenshot({ path: `${outputDir}/forum-detail-desktop.png`, fullPage: true })
  }

  await context.close()
}

/** captureMobile 生成 iPhone 11 截图。 */
async function captureMobile(browser) {
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 2,
    isMobile: true,
    hasTouch: true,
    userAgent:
      'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1',
  })
  const page = await context.newPage()

  await openLanding(page)
  await page.screenshot({ path: `${outputDir}/landing-mobile.png`, fullPage: true })

  await openReader(page)
  await page.screenshot({ path: `${outputDir}/forum-list-mobile.png`, fullPage: true })

  if (await hasPosts(page)) {
    await page.getByTestId('post-card').first().click()
    await page.locator('.post-content').waitFor({ state: 'visible' })
    await settle(page)
    await page.screenshot({ path: `${outputDir}/forum-detail-mobile.png`, fullPage: true })
  }

  await context.close()
}

async function main() {
  await mkdir(outputDir, { recursive: true })
  const browser = await chromium.launch({ executablePath })
  await captureDesktop(browser)
  await captureMobile(browser)
  await browser.close()
  console.log(`截图已输出到 ${outputDir}`)
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})
