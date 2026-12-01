// 展示层格式化工具：所有函数都是纯函数，便于单测与复用。
// 时间统一按浏览器本地时区展示，后端返回 UTC 字符串。

const pad = (value: number): string => value.toString().padStart(2, '0')

/**
 * formatDate 输出 YYYY-MM-DD。
 *
 * @param value RFC3339 时间字符串。
 * @returns 本地日期；非法输入返回 "—"。
 */
export function formatDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

/**
 * formatDateTime 输出 YYYY-MM-DD HH:mm。
 *
 * @param value RFC3339 时间字符串。
 * @returns 本地日期时间；非法输入返回 "—"。
 */
export function formatDateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return `${formatDate(value)} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

/**
 * formatRelativeTime 输出中文相对时间。
 *
 * 规则：<45s 刚刚；<60m N 分钟前；<24h N 小时前；<7d N 天前；否则日期。
 * 入参为空或非法时返回 "—"。
 */
export function formatRelativeTime(value: string | null | undefined): string {
  if (!value) {
    return '—'
  }
  const time = new Date(value).getTime()
  if (Number.isNaN(time)) {
    return '—'
  }
  const diff = Date.now() - time
  if (diff < 45_000) {
    return '刚刚'
  }
  const minutes = Math.floor(diff / 60_000)
  if (minutes < 60) {
    return `${minutes} 分钟前`
  }
  const hours = Math.floor(minutes / 60)
  if (hours < 24) {
    return `${hours} 小时前`
  }
  const days = Math.floor(hours / 24)
  if (days < 7) {
    return `${days} 天前`
  }
  return formatDate(value)
}

/**
 * formatCompactNumber 输出紧凑数字（Hero 统计用）。
 *
 * 规则：>=1000 用 k 后缀并保留一位小数（>=10000 不留小数）。
 */
export function formatCompactNumber(value: number): string {
  if (!Number.isFinite(value) || value < 0) {
    return '0'
  }
  if (value >= 10_000) {
    return `${(value / 1000).toFixed(0)}k`
  }
  if (value >= 1000) {
    return `${(value / 1000).toFixed(1)}k`
  }
  return String(value)
}

/**
 * formatNumber 输出带千分位的整数（侧边栏统计用）。
 */
export function formatNumber(value: number): string {
  if (!Number.isFinite(value)) {
    return '0'
  }
  return new Intl.NumberFormat('zh-CN').format(value)
}

/**
 * readingMinutes 估算阅读时长。
 *
 * @param contentLength 字符数；按每分钟 500 字估算，最少 1 分钟。
 */
export function readingMinutes(contentLength: number): number {
  return Math.max(1, Math.ceil(contentLength / 500))
}

/**
 * avatarColor 根据用户名生成稳定的头像底色。
 *
 * 使用简单哈希而不是随机值，保证同一用户在不同页面颜色一致。
 */
export function avatarColor(seed: string): string {
  let hash = 0
  for (let index = 0; index < seed.length; index += 1) {
    hash = (hash * 31 + seed.charCodeAt(index)) % 360
  }
  return `hsl(${hash} 68% 58%)`
}

/**
 * initialOf 取展示名首字符作为头像文字。
 *
 * 使用 Array.from 正确处理 emoji 等代理对字符。
 */
export function initialOf(name: string): string {
  const trimmed = name.trim()
  if (!trimmed) {
    return 'A'
  }
  const first = Array.from(trimmed)[0]
  return first ? first.toUpperCase() : 'A'
}
