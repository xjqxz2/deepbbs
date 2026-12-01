import { createApp, type Plugin } from 'vue'
import { createPinia } from 'pinia'
import {
  Alert,
  BackTop,
  Button,
  ConfigProvider,
  Drawer,
  Empty,
  Input,
  Pagination,
  Result,
  Skeleton,
  Tag,
  Tooltip,
} from 'ant-design-vue'
import App from './App.vue'
import router from './router'
import 'ant-design-vue/dist/reset.css'
import './styles/tokens.css'
import './styles/global.css'

// 应用装配：Pinia 负责跨页状态（如论坛统计），路由负责页面切换。
const app = createApp(App)

app.use(createPinia())
app.use(router)

// 只注册实际使用的 Ant Design Vue 组件（12 个），避免全量引入造成 1.4MB 体积。
// 新增 a-* 组件时必须同步补充到这里，否则模板会报 "Failed to resolve component"。
const antdComponents: Plugin[] = [
  Alert,
  BackTop,
  Button,
  ConfigProvider,
  Drawer,
  Empty,
  Input,
  Pagination,
  Result,
  Skeleton,
  Tag,
  Tooltip,
] as Plugin[]
for (const component of antdComponents) {
  app.use(component)
}

app.mount('#app')
