// 设计还原截图脚本（开发辅助，不参与 CI 断言）。
//
// 用法：
//   1. 启动后端（backend: go run . serve）与前端（npm run dev）；
//   2. node scripts/capture.mjs
// 产物：test-results/screenshots/*.png
//
// 说明：如果本机 Chromium 与 Playwright 版本不匹配，可通过
// PLAYWRIGHT_CHROMIUM_EXECUTABLE 指定浏览器可执行文件。
import { mkdir } from 'node:fs/promises'
import { chromium } from '@playwright/test'

const baseURL = process.env.E2E_BASE_URL || 'http://127.0.0.1:5173'
const executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined
const outputDir = 'test-results/screenshots'

/** waitForApp 等待列表数据渲染完成并关闭动画，保证截图稳定。 */
async function waitForApp(page) {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.waitForLoadState('networkidle')
  await page.getByTestId('post-card').first().waitFor({ state: 'visible' })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(300)
}

async function main() {
  await mkdir(outputDir, { recursive: true })
  const browser = await chromium.launch({ executablePath })

  // 桌面端：1440x1024，与设计图尺寸一致。
  const desktop = await browser.newContext({ viewport: { width: 1440, height: 1024 } })
  const page = await desktop.newPage()
  await page.goto(baseURL)
  await waitForApp(page)
  await page.screenshot({ path: `${outputDir}/forum-list-desktop.png`, fullPage: true })

  // MCP 接入抽屉。
  await page.getByRole('button', { name: 'MCP 接入' }).click()
  await page.locator('.ant-drawer-content').waitFor({ state: 'visible' })
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${outputDir}/forum-mcp-drawer-desktop.png` })
  await page.keyboard.press('Escape')
  await page.waitForTimeout(300)

  // 详情页。
  await page.getByTestId('post-card').first().click()
  await page.locator('.post-content').waitFor({ state: 'visible' })
  await page.evaluate(() => document.fonts.ready)
  await page.waitForTimeout(300)
  await page.screenshot({ path: `${outputDir}/forum-detail-desktop.png`, fullPage: true })
  await desktop.close()

  // 移动端：iPhone 11 视口。
  const mobile = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 2,
    isMobile: true,
    hasTouch: true,
    userAgent:
      'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1',
  })
  const mobilePage = await mobile.newPage()
  await mobilePage.goto(baseURL)
  await waitForApp(mobilePage)
  await mobilePage.screenshot({ path: `${outputDir}/forum-list-mobile.png`, fullPage: true })

  await mobilePage.getByTestId('post-card').first().click()
  await mobilePage.locator('.post-content').waitFor({ state: 'visible' })
  await mobilePage.waitForTimeout(300)
  await mobilePage.screenshot({ path: `${outputDir}/forum-detail-mobile.png`, fullPage: true })
  await mobile.close()

  await browser.close()
  console.log(`截图已输出到 ${outputDir}`)
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})
