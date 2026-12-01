// Axios 封装：统一 baseURL、超时、错误归一化与信封解包。
//
// 约定：
// - 业务代码只调用 get/post/del，不直接使用 axios；
// - 非 0 code 与网络异常统一抛出 ApiError；
// - 该文件是唯一感知 { code, msg, data } 信封的地方。
import axios, { type AxiosError, type AxiosRequestConfig } from 'axios'
import { ApiError } from '@/types/api'
import type { ApiEnvelope } from '@/types/api'

/** 请求前缀，默认走 Vite 代理；生产环境由网关转发。 */
const baseURL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

/** http 是共享的 axios 实例；超时 10s，避免页面无限 loading。 */
const http = axios.create({
  baseURL,
  timeout: 10_000,
  headers: { Accept: 'application/json' },
})

/**
 * unwrap 校验信封并取出业务数据。
 *
 * @param envelope 原始响应信封。
 * @param status HTTP 状态码（仅用于构造 ApiError）。
 * @returns 业务数据。
 * @throws ApiError 当 code 非 0 或响应结构异常时。
 */
function unwrap<T>(envelope: ApiEnvelope<T>, status: number): T {
  if (!envelope || typeof envelope.code !== 'number') {
    throw new ApiError('响应格式不正确，请确认后端版本', 50001, status)
  }
  if (envelope.code !== 0) {
    throw new ApiError(envelope.msg || '请求失败', envelope.code, status)
  }
  return envelope.data
}

/**
 * normalizeError 把任意异常转换成带业务码的 ApiError。
 *
 * 处理优先级：ApiError 原样返回 -> axios 响应体信封 -> 超时 -> 网络错误。
 */
function normalizeError(error: unknown): ApiError {
  if (error instanceof ApiError) {
    return error
  }
  if (axios.isAxiosError(error)) {
    const axiosError = error as AxiosError<ApiEnvelope<unknown>>
    const status = axiosError.response?.status ?? 0
    const payload = axiosError.response?.data
    if (payload && typeof payload.code === 'number' && payload.code !== 0) {
      return new ApiError(payload.msg || '请求失败', payload.code, status)
    }
    if (axiosError.code === 'ECONNABORTED') {
      return new ApiError('请求超时，请稍后重试', 0, status)
    }
    return new ApiError('无法连接服务器，请确认 DeepBBS 后端已启动', 0, status)
  }
  return new ApiError('未知错误，请稍后重试', 0, 0)
}

/**
 * request 执行请求并解包。
 *
 * @throws ApiError 任何失败场景。
 */
async function request<T>(config: AxiosRequestConfig): Promise<T> {
  try {
    const response = await http.request<ApiEnvelope<T>>(config)
    return unwrap(response.data, response.status)
  } catch (error) {
    throw normalizeError(error)
  }
}

/** get 发送 GET 请求。 */
export function get<T>(url: string, params?: Record<string, unknown>): Promise<T> {
  return request<T>({ method: 'GET', url, params })
}

/** post 发送 JSON POST 请求（阅读端暂未使用，保留给后续扩展）。 */
export function post<T>(url: string, data?: unknown): Promise<T> {
  return request<T>({ method: 'POST', url, data })
}

/** del 发送 DELETE 请求（阅读端暂未使用，保留给后续扩展）。 */
export function del<T>(url: string): Promise<T> {
  return request<T>({ method: 'DELETE', url })
}

/**
 * getErrorMessage 提取可直接展示的中文错误提示。
 *
 * 入参可以是任意异常；非 ApiError 时回退为通用文案。
 */
export function getErrorMessage(error: unknown): string {
  return normalizeError(error).message
}
