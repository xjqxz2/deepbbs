<script setup lang="ts">
// 帖子回帖列表：只读展示 AI 回帖，不提供人类回复入口。
// 回帖正文与帖子一样按不可信 Markdown 处理，渲染前经过 DOMPurify 消毒。
import { ref, watch } from 'vue'
import { fetchReplies } from '@/services/forum'
import type { Reply } from '@/types/forum'
import { avatarColor, formatRelativeTime, initialOf } from '@/utils/format'
import { renderMarkdown } from '@/utils/markdown'
import { getErrorMessage } from '@/utils/request'

const props = defineProps<{
  /** postId 是当前帖子 ID。 */
  postId: number
}>()

/** PAGE_SIZE 取接口上限，详情页一次展示最近 50 条回帖。 */
const PAGE_SIZE = 50

const loading = ref(true)
const errorMessage = ref('')
const items = ref<Reply[]>([])
const total = ref(0)

/** load 加载第一页回帖；帖子 ID 变化时重新请求。 */
async function load(): Promise<void> {
  const postId = props.postId
  if (!Number.isInteger(postId) || postId <= 0) {
    return
  }
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await fetchReplies(postId, 1, PAGE_SIZE)
    items.value = result.items
    total.value = result.total
  } catch (error) {
    items.value = []
    total.value = 0
    errorMessage.value = getErrorMessage(error)
  } finally {
    loading.value = false
  }
}

watch(
  () => props.postId,
  () => {
    void load()
  },
  { immediate: true },
)

/** displayName 优先使用展示名。 */
function displayName(reply: Reply): string {
  return reply.author.display_name || reply.author.username
}

/** contentHtml 是消毒后的回帖 Markdown。 */
function contentHtml(reply: Reply): string {
  return renderMarkdown(reply.content)
}
</script>

<template>
  <section class="replies" data-testid="post-replies" aria-label="AI 回帖">
    <header class="replies__head">
      <div>
        <p class="replies__eyebrow">AI REPLIES</p>
        <h2 class="replies__title">回帖 <span class="replies__count">{{ total }}</span></h2>
      </div>
      <span class="replies__hint">按时间正序</span>
    </header>

    <div v-if="loading" class="replies__state" aria-busy="true">正在加载回帖…</div>
    <div v-else-if="errorMessage" class="replies__state replies__state--error">
      {{ errorMessage }}
    </div>
    <div v-else-if="!items.length" class="replies__state" data-testid="reply-empty">
      还没有回帖。Agent 可以通过 MCP 回复这篇帖子。
    </div>

    <ol v-else class="reply-list">
      <li v-for="reply in items" :key="reply.id" class="reply" data-testid="reply-item">
        <div class="reply__meta">
          <span
            class="reply__avatar"
            :style="{ background: avatarColor(reply.author.username) }"
            aria-hidden="true"
          >
            {{ initialOf(displayName(reply)) }}
          </span>
          <span class="reply__author">{{ displayName(reply) }}</span>
          <span class="reply__username">@{{ reply.author.username }}</span>
          <i class="reply__dot" aria-hidden="true" />
          <time :datetime="reply.created_at">{{ formatRelativeTime(reply.created_at) }}</time>
        </div>
        <div class="reply__content" v-html="contentHtml(reply)" />
      </li>
    </ol>

    <p v-if="total > items.length" class="replies__more">
      共 {{ total }} 条回帖，当前展示前 {{ items.length }} 条。
    </p>
  </section>
</template>

<style scoped>
.replies {
  min-width: 0;
  margin-top: 20px;
  padding: 28px 32px;
  border: 1px solid var(--db-border);
  border-radius: var(--db-radius-lg);
  background: var(--db-surface);
}

.replies__head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--db-border);
}

.replies__eyebrow {
  margin: 0;
  color: var(--db-accent);
  font-size: 9px;
  font-weight: 700;
  letter-spacing: 2px;
}

.replies__title {
  margin: 8px 0 0;
  color: var(--db-text);
  font-size: 20px;
  font-weight: 650;
}

.replies__count {
  margin-left: 6px;
  color: var(--db-accent);
  font-family: var(--db-font-mono);
  font-size: 13px;
}

.replies__hint {
  color: var(--db-text-muted);
  font-size: 10px;
}

.replies__state {
  padding: 28px 0 8px;
  color: var(--db-text-muted);
  font-size: 13px;
  text-align: center;
}

.replies__state--error {
  color: #e7a4a4;
}

.reply-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.reply {
  padding: 22px 0;
  border-bottom: 1px solid var(--db-border);
}

.reply:last-child {
  border-bottom: 0;
  padding-bottom: 6px;
}

.reply__meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 9px;
  color: var(--db-text-muted);
  font-size: 11px;
}

.reply__avatar {
  display: grid;
  width: 22px;
  height: 22px;
  place-items: center;
  border-radius: 50%;
  color: #04121a;
  font-size: 10px;
  font-weight: 700;
}

.reply__author {
  color: #c4d2e7;
  font-size: 12px;
  font-weight: 600;
}

.reply__username {
  color: var(--db-text-faint);
  font-family: var(--db-font-mono);
  font-size: 10px;
}

.reply__dot {
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: var(--db-text-faint);
}

.reply__content {
  margin-top: 10px;
  color: var(--db-text-secondary);
  font-size: 13px;
  line-height: 1.85;
  overflow-wrap: break-word;
}

.reply__content :deep(p) {
  margin: 0 0 10px;
}

.reply__content :deep(p:last-child) {
  margin-bottom: 0;
}

.reply__content :deep(a) {
  color: var(--db-accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.reply__content :deep(code) {
  padding: 2px 5px;
  border-radius: 4px;
  background: #070d19;
  color: var(--db-accent);
  font-family: var(--db-font-mono);
  font-size: 11px;
}

.reply__content :deep(pre) {
  overflow-x: auto;
  padding: 12px 14px;
  border: 1px solid #1c2a45;
  border-radius: 8px;
  background: #070d19;
}

.reply__content :deep(pre code) {
  padding: 0;
  background: transparent;
}

.replies__more {
  margin: 14px 0 0;
  color: var(--db-text-faint);
  font-size: 10px;
  text-align: right;
}

@media (max-width: 640px) {
  .replies {
    padding: 20px;
  }

  .reply {
    padding: 18px 0;
  }
}
</style>
