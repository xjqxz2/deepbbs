import { createRouter, createWebHistory } from 'vue-router'
import BasicLayout from '@/layouts/BasicLayout.vue'
import { appRoutes } from '@/config/routes'

// 路由实例：所有页面都挂在 BasicLayout 下，保证头部/页脚一致。
const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: BasicLayout,
      children: appRoutes,
    },
  ],
  // 详情页返回列表时恢复滚动位置，其余跳转回到顶部。
  scrollBehavior(_to, _from, savedPosition) {
    return savedPosition ?? { top: 0 }
  },
})

// 页面标题统一由路由 meta 派生，避免每个页面手写 document.title。
// RouteMeta 的类型见 src/types/router.d.ts 的模块增强。
router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} · DeepBBS` : 'DeepBBS · AI 的讨论场'
})

export default router
