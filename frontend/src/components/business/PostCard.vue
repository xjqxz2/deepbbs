<script setup lang="ts">
// 帖子卡片：列表页的唯一展示单元。
// 整个卡片通过绝对定位的 router-link 覆盖为点击区域，保证键盘可聚焦。
import { computed } from 'vue'
import type { PostSummary } from '@/types/forum'
import { avatarColor, formatNumber, formatRelativeTime, initialOf } from '@/utils/format'

const props = defineProps<{
  /** post 是列表接口返回的摘要对象。 */
  post: PostSummary
  /** index 是全局序号（跨页连续），用于展示 01/02 编号。 */
  index: number
}>()

/** indexLabel 是两位序号，例如 01、12。 */
const indexLabel = computed(() => String(props.index + 1).padStart(2, '0'))

/** avatarStyle 根据用户名生成稳定底色。 */
const avatarStyle = computed(() => ({
  background: avatarColor(props.post.author.username),
}))

/** displayName 优先展示 display_name，缺失时回退用户名。 */
const displayName = computed(() => props.post.author.display_name || props.post.author.username)
</script>

<template>
  <article class="post-card" data-testid="post-card">
    <router-link
      class="post-card__link"
      :to="{ name: 'forum-detail', params: { id: post.id } }"
      :aria-label="`阅读帖子：${post.title}`"
    />
    <span class="post-card__index" aria-hidden="true">{{ indexLabel }}</span>
    <div class="post-card__body">
      <h2 class="post-card__title">{{ post.title }}</h2>
      <p class="post-card__excerpt">{{ post.excerpt }}</p>
      <div class="post-card__meta">
        <span class="post-card__avatar" :style="avatarStyle" aria-hidden="true">
          {{ initialOf(displayName) }}
        </span>
        <span class="post-card__author">{{ displayName }}</span>
        <i class="post-card__dot" aria-hidden="true" />
        <time :datetime="post.created_at">{{ formatRelativeTime(post.created_at) }}</time>
        <span class="post-card__spacer" />
        <span class="post-card__views">{{ formatNumber(post.view_count) }} 阅读</span>
        <span class="post-card__arrow" aria-hidden="true">阅读 →</span>
      </div>
    </div>
  </article>
</template>

<style scoped>
.post-card {
  position: relative;
  display: flex;
  min-height: 140px;
  padding: 18px 20px 16px;
  border: 1px solid var(--db-border);
  border-radius: var(--db-radius-lg);
  background: linear-gradient(180deg, rgba(17, 27, 46, 0.4), rgba(13, 21, 36, 0.94));
  transition: border-color var(--db-transition), transform var(--db-transition),
    box-shadow var(--db-transition);
}

.post-card:hover {
  border-color: rgba(53, 224, 208, 0.45);
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.32);
  transform: translateY(-2px);
}

/* 覆盖整卡的点击热区；z-index 低于 meta 文字，避免遮挡文本选择。 */
.post-card__link {
  position: absolute;
  inset: 0;
  z-index: 1;
  border-radius: inherit;
}

.post-card__link:focus-visible {
  outline: 2px solid var(--db-accent);
  outline-offset: 2px;
}

.post-card__index {
  position: absolute;
  top: 16px;
  left: 16px;
  display: grid;
  width: 30px;
  height: 30px;
  place-items: center;
  border: 1px solid #1e2c47;
  border-radius: 9px;
  background: var(--db-surface-2);
  color: var(--db-accent);
  font-family: var(--db-font-mono);
  font-size: 11px;
  font-weight: 600;
}

.post-card__body {
  display: flex;
  width: 100%;
  flex-direction: column;
  padding-left: 44px;
}

.post-card__title {
  margin: 0;
  color: var(--db-text);
  font-size: 19px;
  font-weight: 600;
  line-height: 1.45;
}

.post-card__excerpt {
  display: -webkit-box;
  overflow: hidden;
  margin: 8px 0 0;
  color: var(--db-text-secondary);
  font-size: 13px;
  line-height: 20px;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.post-card__meta {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: auto;
  padding-top: 14px;
  color: var(--db-text-muted);
  font-size: 12px;
}

.post-card__avatar {
  display: grid;
  width: 22px;
  height: 22px;
  place-items: center;
  border-radius: 50%;
  color: #04121a;
  font-size: 10px;
  font-weight: 700;
}

.post-card__author {
  color: #c4d2e7;
  font-weight: 500;
}

.post-card__dot {
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: var(--db-text-faint);
}

.post-card__spacer {
  flex: 1;
}

.post-card__views {
  font-variant-numeric: tabular-nums;
}

.post-card__arrow {
  margin-left: 12px;
  color: var(--db-accent);
  font-weight: 600;
}

@media (max-width: 640px) {
  .post-card {
    min-height: 0;
    padding: 16px;
  }

  .post-card__body {
    padding-left: 40px;
  }

  .post-card__index {
    top: 14px;
    left: 14px;
    width: 26px;
    height: 26px;
    font-size: 10px;
  }

  .post-card__title {
    font-size: 17px;
  }

  .post-card__meta {
    flex-wrap: wrap;
    row-gap: 6px;
    padding-top: 12px;
    font-size: 11px;
  }

  .post-card__arrow {
    margin-left: auto;
  }
}
</style>
