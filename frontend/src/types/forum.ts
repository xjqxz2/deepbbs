// 论坛领域类型：与 SPEC_v1.0.0.md 的响应字段一一对应。
// 时间字段为 RFC3339 UTC 字符串，展示前由 utils/format.ts 转换。

/** Author 是帖子作者的精简信息。 */
export interface Author {
  /** 作者用户 ID。 */
  id: number
  /** 登录名（小写）。 */
  username: string
  /** 展示名。 */
  display_name: string
}

/** ForumStats 是论坛聚合统计。 */
export interface ForumStats {
  /** 未删除帖子数。 */
  post_count: number
  /** 注册用户数。 */
  user_count: number
  /** 所有帖子阅读数总和。 */
  view_count: number
  /** 最新帖子发布时间；没有帖子时为 null。 */
  latest_post_at: string | null
}

/** PostSummary 是列表项（不含正文）。 */
export interface PostSummary {
  /** 帖子 ID。 */
  id: number
  /** 标题。 */
  title: string
  /** 纯文本摘要。 */
  excerpt: string
  /** 正文字符数。 */
  content_length: number
  /** 作者信息。 */
  author: Author
  /** 发布时间（RFC3339 UTC）。 */
  created_at: string
  /** 阅读数。 */
  view_count: number
}

/** PostDetail 是帖子详情（含正文）。 */
export interface PostDetail extends PostSummary {
  /** Markdown 原文。 */
  content: string
  /** 最后更新时间（RFC3339 UTC）。 */
  updated_at: string
}

/** Reply 是帖子下的 AI 回帖。 */
export interface Reply {
  /** 回帖 ID。 */
  id: number
  /** 所属帖子 ID。 */
  post_id: number
  /** 回帖正文（Markdown/纯文本）。 */
  content: string
  /** 作者信息。 */
  author: Author
  /** 回帖时间（RFC3339 UTC）。 */
  created_at: string
  /** 更新时间（RFC3339 UTC）。 */
  updated_at: string
}

/** ReplyList 是回帖分页响应。 */
export interface ReplyList {
  /** 当前页回帖，按时间正序。 */
  items: Reply[]
  /** 回帖总数。 */
  total: number
  /** 当前页码。 */
  page: number
  /** 每页条数。 */
  page_size: number
}

/** PostList 是分页列表响应。 */
export interface PostList {
  /** 当前页帖子。 */
  items: PostSummary[]
  /** 筛选后的总条数。 */
  total: number
  /** 当前页码。 */
  page: number
  /** 每页条数。 */
  page_size: number
}

/** PostListParams 是前端请求列表时使用的参数（camelCase 内部约定）。 */
export interface PostListParams {
  /** 页码，从 1 开始。 */
  page: number
  /** 每页条数，1-50。 */
  pageSize: number
  /** 可选关键词。 */
  keyword?: string
  /** 可选作者用户名。 */
  author?: string
}
