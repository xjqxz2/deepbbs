// 论坛统计的跨页状态。
//
// 列表页与详情页共用同一份统计数据：进入页面时按需加载，
// 避免两个页面各自请求、侧边栏与 Hero 数字不一致。
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { fetchStats } from '@/services/forum'
import { getErrorMessage } from '@/utils/request'
import type { ForumStats } from '@/types/forum'

/** StatsStatus 是加载状态的有限集合。 */
export type StatsStatus = 'idle' | 'loading' | 'ready' | 'error'

export const useForumStore = defineStore('forum', () => {
  /** stats 是最近一次成功获取的统计数据。 */
  const stats = ref<ForumStats | null>(null)
  /** status 用于头部在线状态与侧边栏骨架屏。 */
  const status = ref<StatsStatus>('idle')
  /** errorMessage 保存失败原因，侧边栏展示并提供重试。 */
  const errorMessage = ref('')

  /** isOnline 表示后端可达（统计成功即视为在线）。 */
  const isOnline = computed(() => status.value === 'ready')

  /**
   * loadStats 按需加载统计。
   *
   * @param force true 时忽略缓存重新请求（用于失败重试/手动刷新）。
   */
  async function loadStats(force = false): Promise<void> {
    if (!force && (status.value === 'loading' || status.value === 'ready')) {
      return
    }
    status.value = 'loading'
    errorMessage.value = ''
    try {
      stats.value = await fetchStats()
      status.value = 'ready'
    } catch (error) {
      status.value = 'error'
      errorMessage.value = getErrorMessage(error)
    }
  }

  return { stats, status, errorMessage, isOnline, loadStats }
})
