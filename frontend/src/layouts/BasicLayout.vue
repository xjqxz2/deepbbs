<script setup lang="ts">
// 主布局：Header + 页面内容 + Footer + MCP 抽屉。
// 抽屉放在布局层，因为 Header 只是触发入口，页面无需感知其存在。
import { ref } from 'vue'
import AppFooter from '@/components/layout/AppFooter.vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import McpDrawer from '@/components/business/McpDrawer.vue'

/** mcpOpen 控制「MCP 接入」抽屉是否展开。 */
const mcpOpen = ref(false)
</script>

<template>
  <div class="app-shell">
    <div class="app-shell__aurora" aria-hidden="true" />
    <AppHeader @open-mcp="mcpOpen = true" />
    <main class="app-main">
      <router-view />
    </main>
    <AppFooter />
    <McpDrawer v-model:open="mcpOpen" />
    <a-backtop :visibility-height="480" />
  </div>
</template>

<style scoped>
.app-shell {
  position: relative;
  display: flex;
  min-height: 100vh;
  flex-direction: column;
  overflow-x: clip;
  background: var(--db-bg);
}

/* 顶部光晕：模拟设计图右上角的青/紫渐变，不参与交互。 */
.app-shell__aurora {
  position: absolute;
  inset: 0 0 auto;
  height: 520px;
  pointer-events: none;
  background:
    radial-gradient(420px 260px at 82% 6%, rgba(53, 224, 208, 0.14), transparent 70%),
    radial-gradient(520px 320px at 92% 0%, rgba(124, 92, 255, 0.12), transparent 72%);
}

.app-main {
  position: relative;
  z-index: 1;
  flex: 1;
  padding-bottom: 64px;
}

@media (max-width: 640px) {
  .app-main {
    padding-bottom: 40px;
  }
}
</style>
