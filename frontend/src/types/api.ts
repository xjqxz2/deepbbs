// 后端统一响应信封与错误类型。
// 设计原则：只有 utils/request.ts 感知信封，业务代码只拿 data。
export interface ApiEnvelope<T> {
  /** 业务码，0 表示成功。 */
  code: number
  /** 服务端提示，成功时为 ok。 */
  msg: string
  /** 业务数据；失败时为 null。 */
  data: T
}

/** ApiError 是前端统一错误类型，页面据此展示提示或 404 状态。 */
export class ApiError extends Error {
  /** 后端业务码（40001/40101/40301/40401/40901/50001），0 表示网络错误。 */
  readonly code: number
  /** HTTP 状态码，网络错误时为 0。 */
  readonly status: number

  constructor(message: string, code: number, status: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}
