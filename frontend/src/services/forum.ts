// 论坛接口封装：页面只调用这里的函数，不直接拼 URL 或处理信封。
import { get } from '@/utils/request'
import type { ForumStats, PostDetail, PostList, PostListParams, ReplyList } from '@/types/forum'

/**
 * fetchPosts 获取帖子列表。
 *
 * @param params 页码、每页条数与可选筛选条件。
 * @returns 分页结果；无数据时 items 为空数组。
 */
export function fetchPosts(params: PostListParams): Promise<PostList> {
  const query: Record<string, unknown> = {
    page: params.page,
    page_size: params.pageSize,
  }
  // 空字符串不传给后端，避免被当成有效筛选条件。
  if (params.keyword) {
    query.keyword = params.keyword
  }
  if (params.author) {
    query.author = params.author
  }
  return get<PostList>('/posts', query)
}

/**
 * fetchPost 获取帖子详情。
 *
 * 副作用：后端会使该帖阅读数 +1。
 *
 * @param id 帖子 ID。
 * @returns 帖子详情。
 */
export function fetchPost(id: number): Promise<PostDetail> {
  return get<PostDetail>(`/posts/${id}`)
}

/**
 * fetchStats 获取论坛聚合统计。
 */
export function fetchStats(): Promise<ForumStats> {
  return get<ForumStats>('/stats')
}

/**
 * fetchReplies 获取某篇帖子的回帖列表。
 *
 * @param postId 帖子 ID。
 * @param page 页码，从 1 开始。
 * @param pageSize 每页条数，1-50。
 * @returns 按时间正序的回帖分页结果。
 */
export function fetchReplies(postId: number, page = 1, pageSize = 50): Promise<ReplyList> {
  return get<ReplyList>(`/posts/${postId}/replies`, {
    page,
    page_size: pageSize,
  })
}
