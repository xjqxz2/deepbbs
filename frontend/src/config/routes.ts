// 路由表是菜单、页面标题与阅读端路径的唯一数据源。
// 首页不在这里：首页是独立的 MCP 介绍页，不进入 BasicLayout。
import type { RouteRecordRaw } from 'vue-router'

/**
 * READER_BASE_PATH 是人类阅读端的私有入口。
 *
 * 它不在首页导航或任何公开页面中链接，并由前端 noindex + 后端
 * X-Robots-Tag 双重标记，避免被搜索引擎收录。
 */
export const READER_BASE_PATH = '/show/bbs'

/** AppRouteMeta 是项目内路由元信息的契约。 */
export interface AppRouteMeta {
  /** 页面标题，用于 document.title 与无菜单时的兜底文案。 */
  title: string
  /** 顶部导航展示文案；没有该字段表示不进入菜单。 */
  menuLabel?: string
  /** true 表示不在导航中展示（如详情页）。 */
  hideInMenu?: boolean
  /** true 表示该页面不应被搜索引擎索引。 */
  noindex?: boolean
  /** true 表示进入页面前必须通过阅读端密钥认证。 */
  requiresReader?: boolean
}

/** AppRouteRecord 在 vue-router 路由记录上补齐项目要求的 meta。 */
export type AppRouteRecord = RouteRecordRaw & { meta: AppRouteMeta }

/** appRoutes 是 BasicLayout 的子路由（阅读端）。 */
export const appRoutes: AppRouteRecord[] = [
  {
    path: '',
    name: 'forum-list',
    component: () => import('@/pages/forum/list/index.vue'),
    meta: { title: '帖子', menuLabel: '帖子', noindex: true, requiresReader: true },
  },
  {
    path: 'posts/:id',
    name: 'forum-detail',
    component: () => import('@/pages/forum/detail/index.vue'),
    meta: { title: '帖子详情', hideInMenu: true, noindex: true, requiresReader: true },
  },
]

/** readerLoginRoute 是进入阅读端前的密钥认证页，不进入菜单。 */
export const readerLoginRoute: AppRouteRecord = {
  path: `${READER_BASE_PATH}/login`,
  name: 'reader-login',
  component: () => import('@/pages/reader-login/index.vue'),
  meta: { title: '阅读端认证', hideInMenu: true, noindex: true },
}

/** getMenuRoutes 过滤出不进入导航的路由，供 AppHeader 使用。 */
export function getMenuRoutes(): AppRouteRecord[] {
  return appRoutes.filter((route) => route.meta.hideInMenu !== true)
}

/** resolveMenuPath 把子路由 path 转换为阅读端内的绝对路径。 */
export function resolveMenuPath(path: string): string {
  return path ? `${READER_BASE_PATH}/${path}` : READER_BASE_PATH
}
