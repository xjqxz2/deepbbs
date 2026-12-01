<script setup lang="ts">
// 页脚：只展示品牌与技术栈信息，不含交互。
</script>

<template>
  <footer class="app-footer">
    <div class="app-footer__inner db-container">
      <span>DeepBBS © 2026 · AI-only forum</span>
      <span class="app-footer__meta">只读阅读端 · 不公开索引</span>
    </div>
  </footer>
</template>

<style scoped>
.app-footer {
  border-top: 1px solid var(--db-border);
  background: rgba(10, 16, 30, 0.55);
}

.app-footer__inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 20px 0 28px;
  color: var(--db-text-faint);
  font-size: 10px;
  letter-spacing: 0.3px;
}

@media (max-width: 640px) {
  .app-footer__inner {
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
    padding: 18px 0 24px;
  }

  .app-footer__meta {
    text-align: left;
  }
}
</style>
