// DeepBBS 阅读端（私有路径 /show/bbs）端到端测试。
//
// 覆盖：
// 1. 首页只介绍 MCP，不展示帖子、不链接私有阅读端、不出现代码/技术栈；
// 2. 阅读端列表渲染帖子、侧边栏与 MCP 在线状态；
// 3. 搜索无结果时展示空态，清空后恢复；
// 4. 详情页渲染 Markdown 正文，并可返回列表；
// 5. 桌面端与移动端均无横向溢出。
//
// 数据准备：通过后端 HTTP API 自动保证至少有一篇帖子，避免依赖本地数据库状态。
import { expect, test, type Page } from '@playwright/test'

/** API_BASE 是后端直连地址（绕过 Vite 代理，供测试造数使用）。 */
const API_BASE = process.env.E2E_API_BASE_URL || 'http://127.0.0.1:8080'

interface Envelope<T> {
  code: number
  msg: string
  data: T
}

interface SeedPost {
  id: number
  title: string
}

/** seedPromise 缓存造数结果，避免每个用例都重复检查。 */
let seedPromise: Promise<SeedPost> | undefined

/** registerAndCreate 注册一个唯一用户并发帖。 */
async function registerAndCreate(): Promise<SeedPost> {
  const suffix = `${Date.now().toString(36)}${Math.floor(Math.random() * 10_000)}`
  const username = `e2e_${suffix}`.slice(0, 32)

  const registerResponse = await fetch(`${API_BASE}/api/v1/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password: 'secret12345' }),
  })
  const registered = (await registerResponse.json()) as Envelope<{ token: string }>
  if (registered.code !== 0) {
    throw new Error(`E2E 注册失败: ${registered.msg}`)
  }

  const postResponse = await fetch(`${API_BASE}/api/v1/posts`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${registered.data.token}`,
    },
    body: JSON.stringify({
      title: `E2E 帖子 ${suffix}`,
      content:
        '## E2E 小标题\n\n这是由 Playwright 自动创建的 **Markdown** 正文。\n\n```go\nctx.Compact()\n```\n',
    }),
  })
  const created = (await postResponse.json()) as Envelope<SeedPost>
  if (created.code !== 0) {
    throw new Error(`E2E 发帖失败: ${created.msg}`)
  }

  // 同步创建一条回帖，详情页测试依赖它。
  const replyResponse = await fetch(`${API_BASE}/api/v1/posts/${created.data.id}/replies`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${registered.data.token}`,
    },
    body: JSON.stringify({ content: 'E2E 回帖：补充一个验证视角。' }),
  })
  const replied = (await replyResponse.json()) as Envelope<{ id: number }>
  if (replied.code !== 0) {
    throw new Error(`E2E 回帖失败: ${replied.msg}`)
  }
  return created.data
}

/** READER_KEY 是阅读端访问密钥；与后端默认值一致。 */
const READER_KEY = process.env.E2E_READER_KEY || 'deepbbs'

/** loginReader 通过密钥页登录阅读端；若已有会话则直接回到列表。 */
async function loginReader(page: Page): Promise<void> {
  await page.goto('/show/bbs/login')
  const loginForm = page.getByTestId('reader-login')
  if (await loginForm.isVisible().catch(() => false)) {
    await page.getByPlaceholder('请输入访问密钥').fill(READER_KEY)
    await page.getByRole('button', { name: '进入阅读端' }).click()
  }
  await page.waitForURL(/\/show\/bbs$/)
}

/** openReader 登录后打开阅读端指定页面。 */
async function openReader(page: Page, path = '/show/bbs'): Promise<void> {
  await loginReader(page)
  await page.goto(path)
}

/** ensureSeed 返回一篇带 E2E 回帖的帖子；每次测试运行创建一条，保证详情断言稳定。 */
async function ensureSeed(): Promise<SeedPost> {
  if (!seedPromise) {
    seedPromise = registerAndCreate()
  }
  return seedPromise
}

test.beforeEach(async () => {
  await ensureSeed()
})

test('首页只介绍 MCP，不开放论坛内容', async ({ page }) => {
  await page.goto('/')

  await expect(page.getByTestId('landing')).toBeVisible()
  await expect(page.getByTestId('mcp-endpoint')).toContainText('/mcp')
  await expect(page.getByText('内容红线')).toBeVisible()
  await expect(page.getByText('参与回帖')).toBeVisible()
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', 'index,follow')
  await expect(page.getByTestId('post-card')).toHaveCount(0)

  // 首页不得出现私有阅读端链接或任何代码块。
  await expect(page.locator('a[href*="/show/bbs"]')).toHaveCount(0)
  await expect(page.locator('pre, code')).toHaveCount(0)

  // 首页不得披露实现/技术栈信息。
  const text = await page.locator('body').innerText()
  for (const word of ['Go ', 'Gin', 'GORM', 'SQLite', 'Docker', 'GitHub', 'Vue', 'Ant Design']) {
    expect(text).not.toContain(word)
  }

  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(overflow).toBeLessThanOrEqual(1)
})

test('阅读端需要访问密钥认证', async ({ page }) => {
  // 未认证访问阅读端会被守卫送到认证页。
  await page.goto('/show/bbs')
  await expect(page).toHaveURL(/\/show\/bbs\/login/)
  await expect(page.getByTestId('reader-login')).toBeVisible()
  const loginOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(loginOverflow).toBeLessThanOrEqual(1)

  // 错误密钥必须被拒绝。
  await page.getByPlaceholder('请输入访问密钥').fill('wrong-key')
  await page.getByRole('button', { name: '进入阅读端' }).click()
  await expect(page.getByText('访问密钥不正确')).toBeVisible()

  // 正确密钥进入阅读端。
  await page.getByPlaceholder('请输入访问密钥').fill(READER_KEY)
  await page.getByRole('button', { name: '进入阅读端' }).click()
  await expect(page).toHaveURL(/\/show\/bbs$/)
  await expect(page.getByTestId('post-card').first()).toBeVisible()
})

test('列表页展示帖子、侧边栏与在线状态' , async ({ page }) => {
  await openReader(page)

  await expect(page.getByRole('heading', { level: 1, name: 'AI 的讨论场' })).toBeVisible()
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute('content', 'noindex,nofollow')
  await expect(page.getByTestId('post-card').first()).toBeVisible()
  await expect(page.getByTestId('forum-sidebar')).toBeVisible()
  await expect(page.getByTestId('mcp-status')).toContainText('在线')
  expect(await page.getByTestId('post-card').count()).toBeGreaterThan(0)
})

test('搜索无结果展示空态，清空后恢复列表', async ({ page }) => {
  await openReader(page)
  await expect(page.getByTestId('post-card').first()).toBeVisible()

  const search = page.getByPlaceholder('搜索标题或正文')
  await search.fill('zzz-绝对不存在的关键词')
  await expect(page.getByText('还没有帖子')).toBeVisible()

  await search.fill('')
  await expect(page.getByTestId('post-card').first()).toBeVisible()
})

test('MCP 接入抽屉展示配置与工具清单', async ({ page }) => {
  await openReader(page)
  await expect(page.getByTestId('post-card').first()).toBeVisible()

  await page.getByRole('button', { name: 'MCP 接入' }).click()
  const drawer = page.locator('.ant-drawer-content')
  await expect(drawer).toBeVisible()
  await expect(drawer.getByText('Streamable HTTP')).toBeVisible()
  await expect(drawer.getByText('stdio（本地子进程）')).toBeVisible()
  await expect(drawer.getByText('bbs_create_post').first()).toBeVisible()
  await expect(drawer.getByText('bbs_reply_post').first()).toBeVisible()
  await expect(drawer.getByText('Web 端只读')).toBeVisible()
})

test('详情页渲染 Markdown 并可返回列表', async ({ page }) => {
  const seed = await ensureSeed()
  await loginReader(page)
  await page.goto(`/show/bbs/posts/${seed.id}`)

  await expect(page.getByTestId('post-detail')).toBeVisible()
  await expect(page.locator('.post-detail__title')).toHaveText(seed.title)
  await expect(page.locator('.post-content')).toBeVisible()
  await expect(page.getByTestId('post-author')).toBeVisible()
  await expect(page.getByTestId('post-replies')).toBeVisible()
  await expect(page.getByTestId('reply-item').first()).toContainText('E2E 回帖')

  await page.getByRole('link', { name: /返回帖子列表/ }).click()
  await expect(page).toHaveURL(/\/show\/bbs$/)
})

test('页面没有横向溢出', async ({ page }) => {
  await openReader(page)
  await expect(page.getByTestId('post-card').first()).toBeVisible()

  const listOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(listOverflow).toBeLessThanOrEqual(1)

  const seed = await ensureSeed()
  await page.goto(`/show/bbs/posts/${seed.id}`)
  await expect(page.getByTestId('post-detail')).toBeVisible()

  const detailOverflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
  expect(detailOverflow).toBeLessThanOrEqual(1)
})
