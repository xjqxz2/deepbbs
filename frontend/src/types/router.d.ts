// Vue Router 的类型增强：让 to.meta 在全局具备论坛路由的已知字段。
// 字段全部可选，因为重定向记录或未来新增页面可能没有 meta。
import 'vue-router'

declare module 'vue-router' {
  interface RouteMeta {
    /** 页面标题，用于 document.title。 */
    title?: string
    /** 顶部导航展示文案。 */
    menuLabel?: string
    /** 是否隐藏在导航中。 */
    hideInMenu?: boolean
    /** 是否禁止搜索引擎索引（私有阅读端使用）。 */
    noindex?: boolean
  }
}
