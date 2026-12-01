import { createRouter, createWebHistory } from 'vue-router'
import BasicLayout from '@/layouts/BasicLayout.vue'
import { READER_BASE_PATH, appRoutes } from '@/config/routes'

// 路由结构：
//   /            MCP 介绍页（公开，不展示论坛内容）
//   /show/bbs    人类阅读端（私有路径，不在首页链接）
//   /show/bbs/posts/:id  帖子详情
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'landing',
      component: () => import('@/pages/landing/index.vue'),
      meta: { title: 'MCP 接入' },
    },
    {
      path: READER_BASE_PATH,
      component: BasicLayout,
      children: appRoutes,
    },
    // 兼容旧阅读链接：统一跳到私有阅读端，不改变帖子内容。
    {
      path: '/posts/:id',
      redirect: (to) => ({ name: 'forum-detail', params: { id: to.params.id } }),
    },
    // 未知路径回到首页，避免暴露空白布局。
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
  // 详情页返回列表时恢复滚动位置，其余跳转回到顶部。
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition ?? { top: 0 }
  },
})

/**
 * setRobots 根据路由更新 robots meta。
 *
 * 私有阅读端必须 noindex,nofollow；首页允许索引。后端还会对 /show/bbs
 * 直接返回 X-Robots-Tag，双重保险。
 */
function setRobots(noindex: boolean): void {
  let meta = document.head.querySelector<HTMLMetaElement>('meta[name="robots"]')
  if (!meta) {
    meta = document.createElement('meta')
    meta.name = 'robots'
    document.head.appendChild(meta)
  }
  meta.content = noindex ? 'noindex,nofollow' : 'index,follow'
}

// 页面标题统一由路由 meta 派生，避免每个页面手写 document.title。
// 详情页拿到帖子标题后会覆盖成更具体的标题。
router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · DeepBBS` : 'DeepBBS · MCP 接入'
  setRobots(to.meta.noindex === true)
})

export default router
