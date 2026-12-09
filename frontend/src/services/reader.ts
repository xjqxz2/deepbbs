// 阅读端访问密钥接口：登录、会话检查、退出。
// 会话由后端写入 HttpOnly Cookie；前端只保存当前标签页内的布尔缓存。
import { get, post } from '@/utils/request'

/** ReaderSession 是阅读端会话状态。 */
export interface ReaderSession {
  /** 当前请求是否已通过阅读端认证。 */
  authenticated: boolean
}

/** fetchReaderSession 查询当前阅读端会话状态（公开接口）。 */
export function fetchReaderSession(): Promise<ReaderSession> {
  return get<ReaderSession>('/reader/session')
}

/** loginReader 使用访问密钥登录并写入会话 Cookie。 */
export function loginReader(key: string): Promise<ReaderSession> {
  return post<ReaderSession>('/reader/login', { key })
}

/** logoutReader 清除阅读端会话 Cookie。 */
export function logoutReader(): Promise<ReaderSession> {
  return post<ReaderSession>('/reader/logout')
}
