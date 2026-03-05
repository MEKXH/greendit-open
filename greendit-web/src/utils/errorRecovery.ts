/**
 * 错误恢复策略
 * 提供统一的错误处理和自动重试机制
 */

import { isAxiosError, getErrorStatusCode, getErrorMessage } from './typeConverters'
import { isRequestCancelled } from './requestCancellation'

/**
 * 重试配置选项
 */
export interface RetryOptions {
  /**
   * 最大重试次数
   */
  maxRetries: number

  /**
   * 重试延迟（毫秒）
   */
  retryDelay: number

  /**
   * 是否使用指数退避（每次重试延迟翻倍）
   */
  exponentialBackoff: boolean

  /**
   * 可重试的状态码列表
   * 默认: [408, 429, 500, 502, 503, 504]
   */
  retryableStatusCodes?: number[]

  /**
   * 自定义重试判断函数
   */
  shouldRetry?: (error: unknown, attempt: number) => boolean

  /**
   * 重试前的回调
   */
  onRetry?: (error: unknown, attempt: number) => void
}

/**
 * 默认的重试配置
 */
const DEFAULT_RETRY_OPTIONS: RetryOptions = {
  maxRetries: 3,
  retryDelay: 1000, // 1秒
  exponentialBackoff: true,
  retryableStatusCodes: [408, 429, 500, 502, 503, 504],
}

/**
 * 检查错误是否可重试
 */
export function isRetryableError(
  error: unknown,
  retryableStatusCodes: number[] = DEFAULT_RETRY_OPTIONS.retryableStatusCodes!
): boolean {
  // 请求被取消，不重试
  if (isRequestCancelled(error)) {
    return false
  }

  // 网络错误，可重试
  if (error instanceof Error && error.message === 'Network Error') {
    return true
  }

  // 检查状态码
  const statusCode = getErrorStatusCode(error)
  if (statusCode !== null && retryableStatusCodes.includes(statusCode)) {
    return true
  }

  // 超时错误，可重试
  if (isAxiosError(error) && error.code === 'ECONNABORTED') {
    return true
  }

  return false
}

/**
 * 计算重试延迟时间
 */
function calculateRetryDelay(
  baseDelay: number,
  attempt: number,
  exponentialBackoff: boolean
): number {
  if (exponentialBackoff) {
    // 指数退避: 1s, 2s, 4s, 8s...
    return baseDelay * Math.pow(2, attempt - 1)
  }
  return baseDelay
}

/**
 * 等待指定时间
 */
function delay(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms))
}

/**
 * 带重试机制的异步函数包装器
 *
 * @example
 * ```ts
 * const fetchData = withRetry(
 *   async () => {
 *     const response = await apiClient.get('/api/data')
 *     return response.data
 *   },
 *   {
 *     maxRetries: 3,
 *     retryDelay: 1000,
 *     exponentialBackoff: true
 *   }
 * )
 *
 * const data = await fetchData()
 * ```
 */
export async function withRetry<T>(
  fn: () => Promise<T>,
  options: Partial<RetryOptions> = {}
): Promise<T> {
  const opts = { ...DEFAULT_RETRY_OPTIONS, ...options }
  let lastError: unknown

  for (let attempt = 1; attempt <= opts.maxRetries + 1; attempt++) {
    try {
      return await fn()
    } catch (error) {
      lastError = error

      // 如果已经是最后一次尝试，直接抛出错误
      if (attempt > opts.maxRetries) {
        throw error
      }

      // 检查是否应该重试
      const shouldRetry = opts.shouldRetry
        ? opts.shouldRetry(error, attempt)
        : isRetryableError(error, opts.retryableStatusCodes)

      if (!shouldRetry) {
        throw error
      }

      // 计算延迟时间
      const delayMs = calculateRetryDelay(opts.retryDelay, attempt, opts.exponentialBackoff)

      // 调用重试回调
      if (opts.onRetry) {
        opts.onRetry(error, attempt)
      }

      // 等待后重试
      await delay(delayMs)
    }
  }

  throw lastError
}

/**
 * 创建一个带重试功能的函数
 *
 * @example
 * ```ts
 * const fetchDataWithRetry = createRetryableFunction(
 *   async (id: number) => {
 *     const response = await apiClient.get(`/api/data/${id}`)
 *     return response.data
 *   },
 *   { maxRetries: 3 }
 * )
 *
 * const data = await fetchDataWithRetry(123)
 * ```
 */
export function createRetryableFunction<T extends (...args: any[]) => Promise<any>>(
  fn: T,
  options: Partial<RetryOptions> = {}
): (...args: Parameters<T>) => Promise<Awaited<ReturnType<T>>> {
  return async (...args: Parameters<T>): Promise<Awaited<ReturnType<T>>> => {
    return withRetry(() => fn(...args), options)
  }
}

/**
 * 错误恢复策略类型
 */
export type ErrorRecoveryStrategy = (error: unknown) => Promise<boolean>

/**
 * 错误恢复管理器
 */
export class ErrorRecoveryManager {
  private strategies: Map<string, ErrorRecoveryStrategy>

  constructor() {
    this.strategies = new Map()
  }

  /**
   * 注册错误恢复策略
   */
  register(name: string, strategy: ErrorRecoveryStrategy): void {
    this.strategies.set(name, strategy)
  }

  /**
   * 尝试恢复错误
   * @returns 是否成功恢复
   */
  async recover(error: unknown): Promise<boolean> {
    for (const [name, strategy] of this.strategies.entries()) {
      try {
        const recovered = await strategy(error)
        if (recovered) {
          console.info(`Error recovered by strategy: ${name}`)
          return true
        }
      } catch (strategyError) {
        console.error(`Error recovery strategy '${name}' failed:`, strategyError)
      }
    }

    return false
  }

  /**
   * 移除策略
   */
  unregister(name: string): void {
    this.strategies.delete(name)
  }

  /**
   * 清空所有策略
   */
  clear(): void {
    this.strategies.clear()
  }
}

/**
 * 创建全局错误恢复管理器
 */
export function createErrorRecoveryManager(): ErrorRecoveryManager {
  return new ErrorRecoveryManager()
}

/**
 * 常见的错误恢复策略
 */
export const commonRecoveryStrategies = {
  /**
   * Token 刷新策略
   */
  tokenRefresh: async (error: unknown): Promise<boolean> => {
    const statusCode = getErrorStatusCode(error)
    if (statusCode === 401) {
      // 这里应该调用 token 刷新逻辑
      // 实际实现在 auth store 中
      console.info('Attempting to refresh token...')
      return true
    }
    return false
  },

  /**
   * 网络重连策略
   */
  networkReconnect: async (error: unknown): Promise<boolean> => {
    if (error instanceof Error && error.message === 'Network Error') {
      console.info('Network error detected, waiting for reconnection...')
      // 等待一段时间后重试
      await delay(2000)
      return true
    }
    return false
  },

  /**
   * 缓存降级策略
   */
  cacheFallback: async (error: unknown): Promise<boolean> => {
    // 当服务器错误时，尝试使用缓存数据
    const statusCode = getErrorStatusCode(error)
    if (statusCode && statusCode >= 500) {
      console.info('Server error, attempting to use cached data...')
      // 这里应该尝试从缓存读取数据
      return false // 需要具体实现
    }
    return false
  },
}

/**
 * 用户友好的错误消息映射
 */
export const friendlyErrorMessages: Record<number, string> = {
  400: '请求参数错误，请检查输入',
  401: '登录已过期，请重新登录',
  403: '没有权限执行此操作',
  404: '请求的资源不存在',
  408: '请求超时，请重试',
  429: '请求过于频繁，请稍后再试',
  500: '服务器错误，请稍后再试',
  502: '网关错误，请稍后再试',
  503: '服务暂时不可用，请稍后再试',
  504: '网关超时，请稍后再试',
}

/**
 * 获取用户友好的错误消息
 */
export function getFriendlyErrorMessage(error: unknown): string {
  const statusCode = getErrorStatusCode(error)

  if (statusCode && friendlyErrorMessages[statusCode]) {
    return friendlyErrorMessages[statusCode]
  }

  if (isRequestCancelled(error)) {
    return '请求已取消'
  }

  if (error instanceof Error && error.message === 'Network Error') {
    return '网络连接失败，请检查网络设置'
  }

  return getErrorMessage(error)
}
