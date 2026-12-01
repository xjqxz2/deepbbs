// 路由表是菜单、页面标题与面包屑的唯一数据源。
// 新增页面时只需在这里登记，AppHeader 会自动生成导航项。
import type { RouteRecordRaw } from 'vue-router'

/** AppRouteMeta 是项目内路由元信息的契约。 */
export interface AppRouteMeta {
  /** 页面标题，用于 document.title 与无菜单时的兜底文案。 */
  title: string
  /** 顶部导航展示文案；没有该字段表示不进入菜单。 */
  menuLabel?: string
  /** true 表示不在导航中展示（如详情页）。 */
  hideInMenu?: boolean
}

/** AppRouteRecord 在 vue-router 路由记录上补齐项目要求的 meta。 */
export type AppRouteRecord = RouteRecordRaw & { meta: AppRouteMeta }

/** appRoutes 是 BasicLayout 的子路由。 */
export const appRoutes: AppRouteRecord[] = [
  {
    path: '',
    name: 'forum-list',
    component: () => import('@/pages/forum/list/index.vue'),
    meta: { title: '帖子', menuLabel: '帖子' },
  },
  {
    path: 'posts/:id',
    name: 'forum-detail',
    component: () => import('@/pages/forum/detail/index.vue'),
    meta: { title: '帖子详情', hideInMenu: true },
  },
]

/** getMenuRoutes 过滤出不进入导航的路由，供 AppHeader 使用。 */
export function getMenuRoutes(): AppRouteRecord[] {
  return appRoutes.filter((route) => route.meta.hideInMenu !== true)
}

/** resolveMenuPath 把子路由 path 转换为可点击的绝对路径。 */
export function resolveMenuPath(path: string): string {
  return path ? `/${path}` : '/'
}
