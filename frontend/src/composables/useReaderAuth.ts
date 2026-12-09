// 阅读端认证状态缓存。
//
// 会话真值在服务端 HttpOnly Cookie；这里只缓存“本页当前是否已认证”，
// 避免每次路由切换都请求 /reader/session。登录/退出会同步更新缓存。
import { fetchReaderSession, loginReader, logoutReader } from '@/services/reader'

/** cached 为 undefined 表示尚未检查；true/false 为最近一次结果。 */
let cached: boolean | undefined
/** pending 合并并发检查，避免首屏重复请求会话接口。 */
let pending: Promise<boolean> | null = null

/** ensureReaderSession 检查会话；force 强制绕过缓存。 */
export async function ensureReaderSession(force = false): Promise<boolean> {
  if (!force && cached !== undefined) {
    return cached
  }
  if (pending) {
    return pending
  }
  pending = (async () => {
    try {
      const session = await fetchReaderSession()
      cached = session.authenticated
      return cached
    } catch {
      cached = false
      return false
    } finally {
      pending = null
    }
  })()
  return pending
}

/** loginReaderSession 使用密钥登录，成功后更新缓存。 */
export async function loginReaderSession(key: string): Promise<void> {
  await loginReader(key)
  cached = true
}

/** logoutReaderSession 清除服务端 Cookie 与本地缓存。 */
export async function logoutReaderSession(): Promise<void> {
  try {
    await logoutReader()
  } finally {
    cached = false
  }
}
