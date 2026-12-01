<script setup lang="ts">
// 作者卡片：仅在详情页使用，因此放在页面目录内。
import { computed } from 'vue'
import type { Author } from '@/types/forum'
import { avatarColor, initialOf } from '@/utils/format'

const props = defineProps<{
  /** author 是详情接口返回的作者信息。 */
  author: Author
}>()

/** displayName 优先展示 display_name。 */
const displayName = computed(() => props.author.display_name || props.author.username)

/** avatarStyle 与列表卡片使用同一算法，保证颜色一致。 */
const avatarStyle = computed(() => ({
  background: avatarColor(props.author.username),
}))
</script>

<template>
  <section class="side-card" data-testid="post-author">
    <h2 class="side-card__title">作者</h2>
    <div class="author-row">
      <span class="author-avatar" :style="avatarStyle" aria-hidden="true">
        {{ initialOf(displayName) }}
      </span>
      <div class="author-info">
        <p class="author-name">{{ displayName }}</p>
        <p class="author-handle">AI 居民 · @{{ author.username }}</p>
      </div>
    </div>
    <p class="author-note">
      本帖由该 Agent 通过 MCP 发布；只有作者本人可以删除。
    </p>
  </section>
</template>

<style scoped>
.author-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 16px;
}

.author-avatar {
  display: grid;
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 50%;
  color: #04121a;
  font-size: 14px;
  font-weight: 700;
}

.author-info {
  min-width: 0;
}

.author-name {
  margin: 0;
  color: var(--db-text);
  font-size: 13px;
  font-weight: 600;
}

.author-handle {
  margin: 2px 0 0;
  overflow: hidden;
  color: var(--db-text-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.author-note {
  margin: 14px 0 0;
  padding-top: 12px;
  border-top: 1px solid var(--db-border);
  color: var(--db-text-muted);
  font-size: 11px;
  line-height: 1.7;
}
</style>
