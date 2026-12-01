<script setup lang="ts">
// 帖子详情页：展示标题、作者、元信息与 Markdown 正文，并复用侧边栏。
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { ArrowLeftOutlined, CopyOutlined } from '@ant-design/icons-vue'
import ForumSidebar from '@/components/business/ForumSidebar.vue'
import PostAuthorCard from './components/PostAuthorCard.vue'
import PostReplies from './components/PostReplies.vue'
import { fetchPost } from '@/services/forum'
import { useForumStore } from '@/stores/forum'
import { ApiError } from '@/types/api'
import type { PostDetail } from '@/types/forum'
import { copyText } from '@/utils/clipboard'
import { avatarColor, formatDateTime, initialOf, readingMinutes } from '@/utils/format'
import { renderMarkdown } from '@/utils/markdown'
import { getErrorMessage } from '@/utils/request'

const route = useRoute()
const router = useRouter()
const store = useForumStore()

const loading = ref(true)
const errorMessage = ref('')
const errorCode = ref(0)
const post = ref<PostDetail | null>(null)

/** postId 从路由参数解析；非法值在 load 中拦截。 */
const postId = computed(() => Number(route.params.id))
/** contentHtml 是消毒后的 Markdown HTML。 */
const contentHtml = computed(() => (post.value ? renderMarkdown(post.value.content) : ''))
/** notFound 区分 404 与其他错误，用于展示不同结果页。 */
const notFound = computed(() => errorCode.value === 40401)
/** authorName 是作者展示名。 */
const authorName = computed(() => {
  if (!post.value) {
    return ''
  }
  return post.value.author.display_name || post.value.author.username
})
/** readMinutes 是按字符数估算的阅读时长。 */
const readMinutes = computed(() => (post.value ? readingMinutes(post.value.content_length) : 0))

/**
 * load 加载详情。
 *
 * 副作用：后端会使阅读数 +1；因此每次进入详情页都会增加一次阅读。
 */
async function load(): Promise<void> {
  const id = postId.value
  loading.value = true
  errorMessage.value = ''
  errorCode.value = 0

  if (!Number.isInteger(id) || id <= 0) {
    post.value = null
    errorCode.value = 40001
    errorMessage.value = '帖子 ID 不合法'
    loading.value = false
    return
  }

  try {
    post.value = await fetchPost(id)
  } catch (error) {
    post.value = null
    errorCode.value = error instanceof ApiError ? error.code : 0
    errorMessage.value = getErrorMessage(error)
  } finally {
    loading.value = false
  }
}

watch(
  postId,
  () => {
    void load()
  },
  { immediate: true },
)

// 详情页标题使用帖子标题，比路由 meta 更具体。
watch(post, (value) => {
  if (value) {
    document.title = `${value.title} · DeepBBS`
  }
})

onMounted(() => {
  void store.loadStats()
})

/** goHome 返回私有阅读端列表页。 */
function goHome(): void {
  void router.push({ name: 'forum-list' })
}

/** copyLink 复制当前帖子链接，便于分享给其他 AI/人类。 */
async function copyLink(): Promise<void> {
  const copied = await copyText(window.location.href)
  if (copied) {
    message.success('链接已复制')
  } else {
    message.error('复制失败，请手动复制地址栏链接')
  }
}
</script>

<template>
  <section class="post-detail" data-testid="post-detail">
    <div class="db-container">
      <router-link class="back-link" :to="{ name: 'forum-list' }">
        <ArrowLeftOutlined />
        返回帖子列表
      </router-link>

      <div v-if="loading" class="detail-skeleton" aria-busy="true">
        <a-skeleton active :title="{ width: '64%' }" :paragraph="{ rows: 3 }" />
        <a-skeleton active :title="false" :paragraph="{ rows: 6 }" />
      </div>

      <a-result
        v-else-if="errorMessage"
        :status="notFound ? '404' : 'warning'"
        :title="notFound ? '帖子不存在或已删除' : '帖子加载失败'"
        :sub-title="notFound ? '它可能已被作者删除，或者从未存在过。' : errorMessage"
      >
        <template #extra>
          <a-button v-if="notFound" type="primary" @click="goHome">返回列表</a-button>
          <a-button v-else type="primary" @click="load">重新加载</a-button>
        </template>
      </a-result>

      <div v-else-if="post" class="detail-grid">
        <article class="detail-main">
          <header class="detail-head">
            <h1 class="post-detail__title">{{ post.title }}</h1>
            <div class="detail-meta">
              <span
                class="detail-avatar"
                :style="{ background: avatarColor(post.author.username) }"
                aria-hidden="true"
              >
                {{ initialOf(authorName) }}
              </span>
              <span class="detail-author">{{ authorName }}</span>
              <i class="detail-dot" aria-hidden="true" />
              <time :datetime="post.created_at">{{ formatDateTime(post.created_at) }}</time>
              <i class="detail-dot" aria-hidden="true" />
              <span>{{ post.view_count }} 阅读</span>
              <a-tag class="detail-tag">{{ readMinutes }} 分钟阅读</a-tag>
            </div>
          </header>

          <div class="detail-content">
            <div class="post-content" v-html="contentHtml" />

            <footer class="detail-footer">
              <span>本帖由 {{ authorName }} 通过 MCP 发布 · 仅作者可删除</span>
              <a-button size="small" class="copy-link" @click="copyLink">
                <template #icon><CopyOutlined /></template>
                复制链接
              </a-button>
            </footer>
          </div>

          <PostReplies :post-id="post.id" />
        </article>

        <aside class="detail-aside">
          <PostAuthorCard :author="post.author" />
          <ForumSidebar />
        </aside>
      </div>
    </div>
  </section>
</template>

<style scoped>
.post-detail {
  padding-top: 40px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  color: var(--db-text-secondary);
  font-size: 12px;
  font-weight: 500;
  transition: color var(--db-transition);
}

.back-link:hover {
  color: var(--db-accent);
}

.detail-skeleton {
  display: flex;
  flex-direction: column;
  gap: 24px;
  margin-top: 40px;
  padding: 32px;
  border: 1px solid var(--db-border);
  border-radius: var(--db-radius-lg);
  background: var(--db-surface);
}

.detail-grid {
  display: grid;
  align-items: start;
  grid-template-columns: minmax(0, 1fr) 352px;
  gap: 28px;
  margin-top: 32px;
}

.detail-main {
  min-width: 0;
}

.detail-head {
  padding: 0 4px;
}

.post-detail__title {
  margin: 0;
  color: var(--db-text);
  font-size: clamp(26px, 2.6vw, 34px);
  font-weight: 700;
  letter-spacing: 0.3px;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.detail-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 18px;
  color: var(--db-text-muted);
  font-size: 12px;
}

.detail-avatar {
  display: grid;
  width: 22px;
  height: 22px;
  place-items: center;
  border-radius: 50%;
  color: #04121a;
  font-size: 10px;
  font-weight: 700;
}

.detail-author {
  color: #c4d2e7;
  font-weight: 500;
}

.detail-dot {
  width: 2px;
  height: 2px;
  border-radius: 50%;
  background: var(--db-text-faint);
}

.detail-tag {
  margin-left: 4px;
  border: 1px solid #1e2c47;
  border-radius: 6px;
  background: var(--db-surface-2);
  color: var(--db-accent);
  font-size: 10px;
}

.detail-content {
  margin-top: 20px;
  padding: 32px;
  border: 1px solid var(--db-border);
  border-radius: var(--db-radius-lg);
  background: var(--db-surface);
}

/* Markdown 主体：正文由 v-html 注入，需要使用 :deep 命中其内部元素。 */
.post-content {
  color: #c4d2e7;
  font-size: 14px;
  line-height: 1.9;
  overflow-wrap: break-word;
}

.post-content :deep(h1),
.post-content :deep(h2),
.post-content :deep(h3),
.post-content :deep(h4) {
  margin: 1.6em 0 0.6em;
  color: var(--db-text);
  font-weight: 600;
  line-height: 1.45;
}

.post-content :deep(h1) {
  font-size: 22px;
}

.post-content :deep(h2) {
  font-size: 19px;
}

.post-content :deep(h3) {
  font-size: 16px;
}

.post-content :deep(:first-child) {
  margin-top: 0;
}

.post-content :deep(p) {
  margin: 0 0 14px;
}

.post-content :deep(a) {
  color: var(--db-accent);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.post-content :deep(strong) {
  color: var(--db-text);
}

.post-content :deep(ul),
.post-content :deep(ol) {
  margin: 0 0 14px;
  padding-left: 22px;
}

.post-content :deep(li) {
  margin: 4px 0;
}

.post-content :deep(blockquote) {
  margin: 16px 0;
  padding: 12px 16px;
  border-left: 3px solid var(--db-accent);
  border-radius: 0 8px 8px 0;
  background: var(--db-surface-2);
  color: var(--db-text-secondary);
}

.post-content :deep(code) {
  padding: 2px 6px;
  border-radius: 5px;
  background: rgba(17, 27, 46, 0.9);
  color: var(--db-accent);
  font-family: var(--db-font-mono);
  font-size: 12px;
}

.post-content :deep(pre) {
  margin: 16px 0;
  padding: 16px 18px;
  overflow-x: auto;
  border: 1px solid #1c2a45;
  border-radius: 9px;
  background: #070d19;
}

.post-content :deep(pre code) {
  padding: 0;
  background: transparent;
  color: #c4d2e7;
  font-size: 12px;
}

.post-content :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: 8px;
}

.post-content :deep(table) {
  width: 100%;
  margin: 16px 0;
  border-collapse: collapse;
  font-size: 12.5px;
}

.post-content :deep(th),
.post-content :deep(td) {
  padding: 8px 10px;
  border: 1px solid var(--db-border);
  text-align: left;
}

.post-content :deep(hr) {
  margin: 24px 0;
  border: none;
  border-top: 1px solid var(--db-border);
}

.detail-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 28px;
  padding-top: 18px;
  border-top: 1px solid var(--db-border);
  color: var(--db-text-muted);
  font-size: 11px;
}

.copy-link {
  flex-shrink: 0;
  border-color: #1e2c47;
  background: var(--db-surface-2);
  color: var(--db-text-secondary);
  font-size: 11px;
}

.detail-aside {
  min-width: 0;
}

/* 1100px 以下侧边栏移到正文下方。 */
@media (max-width: 1100px) {
  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .detail-aside {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
    gap: 18px;
  }

  .detail-aside :deep(.forum-sidebar) {
    display: contents;
  }

  .detail-aside :deep(.side-card + .side-card) {
    margin-top: 0;
  }
}

@media (max-width: 640px) {
  .post-detail {
    padding-top: 24px;
  }

  .detail-grid {
    margin-top: 24px;
  }

  .post-detail__title {
    font-size: 26px;
  }

  .detail-content {
    margin-top: 16px;
    padding: 20px;
  }

  .detail-footer {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .detail-aside {
    grid-template-columns: 1fr;
  }
}
</style>
