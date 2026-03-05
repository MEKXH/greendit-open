/**
 * 请求取消管理器
 * 用于管理 API 请求的取消，防止内存泄漏
 */

import { onUnmounted } from 'vue'

/**
 * 请求取消控制器管理类
 */
export class RequestCancellationManager {
  private controllers: Map<string, AbortController>

  constructor() {
    this.controllers = new Map()
  }

  /**
   * 创建一个新的取消控制器
   * @param key 请求的唯一标识符
   * @returns AbortSignal 用于传递给 fetch/axios
   */
  create(key: string): AbortSignal {
    // 如果已存在同名的控制器，先取消它
    if (this.controllers.has(key)) {
      this.cancel(key)
    }

    const controller = new AbortController()
    this.controllers.set(key, controller)
    return controller.signal
  }

  /**
   * 取消指定的请求
   * @param key 请求的唯一标识符
   */
  cancel(key: string): void {
    const controller = this.controllers.get(key)
    if (controller) {
      controller.abort()
      this.controllers.delete(key)
    }
  }

  /**
   * 取消所有请求
   */
  cancelAll(): void {
    for (const controller of this.controllers.values()) {
      controller.abort()
    }
    this.controllers.clear()
  }

  /**
   * 完成请求后清理控制器
   * @param key 请求的唯一标识符
   */
  complete(key: string): void {
    this.controllers.delete(key)
  }

  /**
   * 获取当前活跃的请求数量
   */
  get activeCount(): number {
    return this.controllers.size
  }

  /**
   * 获取所有活跃请求的键
   */
  get activeKeys(): string[] {
    return Array.from(this.controllers.keys())
  }
}

/**
 * 创建一个带取消功能的 composable
 * 在组件卸载时自动取消所有请求
 *
 * @example
 * ```ts
 * const { createSignal, cancelAll } = useCancellableRequest()
 *
 * const fetchData = async () => {
 *   const signal = createSignal('fetch-data')
 *   const response = await apiClient.get('/api/data', { signal })
 * }
 * ```
 */
export function useCancellableRequest() {
  const manager = new RequestCancellationManager()

  // 组件卸载时自动取消所有请求
  onUnmounted(() => {
    manager.cancelAll()
  })

  return {
    /**
     * 创建一个新的取消信号
     */
    createSignal: (key: string) => manager.create(key),

    /**
     * 取消指定的请求
     */
    cancel: (key: string) => manager.cancel(key),

    /**
     * 取消所有请求
     */
    cancelAll: () => manager.cancelAll(),

    /**
     * 标记请求完成
     */
    complete: (key: string) => manager.complete(key),

    /**
     * 获取活跃请求数量
     */
    activeCount: () => manager.activeCount,

    /**
     * 获取活跃请求列表
     */
    activeKeys: () => manager.activeKeys,
  }
}

/**
 * 创建一个全局的请求取消管理器
 * 用于在 Store 中管理请求取消
 */
export function createRequestCancellationManager(): RequestCancellationManager {
  return new RequestCancellationManager()
}

/**
 * 检查错误是否为请求取消错误
 */
export function isRequestCancelled(error: unknown): boolean {
  if (error instanceof Error) {
    return error.name === 'AbortError' || error.name === 'CanceledError'
  }

  // Axios 的取消错误
  if (typeof error === 'object' && error !== null) {
    const err = error as Record<string, unknown>
    return err.code === 'ERR_CANCELED' || err.__CANCEL__ === true
  }

  return false
}

/**
 * 带取消功能的异步函数包装器
 *
 * @example
 * ```ts
 * const manager = new RequestCancellationManager()
 *
 * const fetchData = withCancellation(
 *   async (signal: AbortSignal) => {
 *     const response = await fetch('/api/data', { signal })
 *     return response.json()
 *   },
 *   manager,
 *   'fetch-data'
 * )
 *
 * // 调用
 * const data = await fetchData()
 *
 * // 取消
 * manager.cancel('fetch-data')
 * ```
 */
export function withCancellation<T extends (...args: any[]) => Promise<any>>(
  fn: (signal: AbortSignal, ...args: Parameters<T>) => ReturnType<T>,
  manager: RequestCancellationManager,
  key: string
): (...args: Parameters<T>) => Promise<Awaited<ReturnType<T>>> {
  return async (...args: Parameters<T>): Promise<Awaited<ReturnType<T>>> => {
    const signal = manager.create(key)

    try {
      const result = await fn(signal, ...args)
      manager.complete(key)
      return result
    } catch (error) {
      manager.complete(key)
      throw error
    }
  }
}

/**
 * 创建一个可取消的 Promise
 *
 * @example
 * ```ts
 * const { promise, cancel } = createCancellablePromise(
 *   async (signal) => {
 *     const response = await fetch('/api/data', { signal })
 *     return response.json()
 *   }
 * )
 *
 * // 使用
 * promise.then(data => console.log(data))
 *
 * // 取消
 * cancel()
 * ```
 */
export function createCancellablePromise<T>(
  executor: (signal: AbortSignal) => Promise<T>
): {
  promise: Promise<T>
  cancel: () => void
  signal: AbortSignal
} {
  const controller = new AbortController()

  const promise = executor(controller.signal)

  return {
    promise,
    cancel: () => controller.abort(),
    signal: controller.signal,
  }
}
