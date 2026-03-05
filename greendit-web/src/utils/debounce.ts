/**
 * 防抖节流工具函数
 * 用于防止重复请求和提升性能
 */

/**
 * 防抖函数
 * 在事件被触发n秒后再执行回调，如果在这n秒内又被触发，则重新计时
 *
 * @param func 要执行的函数
 * @param wait 延迟时间(毫秒)
 * @returns 防抖后的函数
 *
 * @example
 * const debouncedSearch = debounce((keyword: string) => {
 *   console.log('搜索:', keyword)
 * }, 300)
 *
 * debouncedSearch('hello')
 * debouncedSearch('hello world') // 只会执行这一次
 */
export function debounce<T extends (...args: any[]) => any>(
  func: T,
  wait: number
): (...args: Parameters<T>) => void {
  let timeoutId: ReturnType<typeof setTimeout> | null = null

  return function debounced(...args: Parameters<T>) {
    if (timeoutId !== null) {
      clearTimeout(timeoutId)
    }

    timeoutId = setTimeout(() => {
      func(...args)
      timeoutId = null
    }, wait)
  }
}

/**
 * 带立即执行的防抖函数
 *
 * @param func 要执行的函数
 * @param wait 延迟时间(毫秒)
 * @param immediate 是否立即执行
 * @returns 防抖后的函数
 */
export function debounceImmediate<T extends (...args: any[]) => any>(
  func: T,
  wait: number,
  immediate = false
): (...args: Parameters<T>) => void {
  let timeoutId: ReturnType<typeof setTimeout> | null = null

  return function debounced(...args: Parameters<T>) {
    const callNow = immediate && timeoutId === null

    if (timeoutId !== null) {
      clearTimeout(timeoutId)
    }

    timeoutId = setTimeout(() => {
      timeoutId = null
      if (!immediate) {
        func(...args)
      }
    }, wait)

    if (callNow) {
      func(...args)
    }
  }
}

/**
 * 节流函数
 * 规定在一个单位时间内，只能触发一次函数。如果这个单位时间内触发多次函数，只有一次生效
 *
 * @param func 要执行的函数
 * @param wait 时间间隔(毫秒)
 * @returns 节流后的函数
 *
 * @example
 * const throttledScroll = throttle(() => {
 *   console.log('滚动事件')
 * }, 200)
 *
 * window.addEventListener('scroll', throttledScroll)
 */
export function throttle<T extends (...args: any[]) => any>(
  func: T,
  wait: number
): (...args: Parameters<T>) => void {
  let lastTime = 0
  let timeoutId: ReturnType<typeof setTimeout> | null = null

  return function throttled(...args: Parameters<T>) {
    const now = Date.now()

    if (now - lastTime >= wait) {
      if (timeoutId !== null) {
        clearTimeout(timeoutId)
        timeoutId = null
      }
      func(...args)
      lastTime = now
    } else if (timeoutId === null) {
      // 确保最后一次调用会被执行
      timeoutId = setTimeout(() => {
        func(...args)
        lastTime = Date.now()
        timeoutId = null
      }, wait - (now - lastTime))
    }
  }
}

/**
 * Promise 防抖
 * 专门用于异步操作的防抖，确保同一时间只有一个请求在进行
 *
 * @param func 异步函数
 * @param wait 延迟时间(毫秒)
 * @returns 防抖后的异步函数
 *
 * @example
 * const debouncedFetch = debounceAsync(async (id: number) => {
 *   const response = await fetch(`/api/posts/${id}`)
 *   return response.json()
 * }, 300)
 *
 * await debouncedFetch(1)
 */
export function debounceAsync<T extends (...args: any[]) => Promise<any>>(
  func: T,
  wait: number
): (...args: Parameters<T>) => Promise<ReturnType<T>> {
  let timeoutId: ReturnType<typeof setTimeout> | null = null
  let lastReject: ((reason: any) => void) | null = null

  return function debounced(...args: Parameters<T>): Promise<ReturnType<T>> {
    return new Promise<ReturnType<T>>((resolve, reject) => {
      if (timeoutId !== null) {
        clearTimeout(timeoutId)
        // 取消之前的 Promise
        if (lastReject) {
          lastReject(new Error('Debounced: Request cancelled'))
        }
      }

      lastReject = reject

      timeoutId = setTimeout(async () => {
        try {
          const result = await func(...args)
          resolve(result)
        } catch (error) {
          reject(error)
        } finally {
          timeoutId = null
          lastReject = null
        }
      }, wait)
    })
  }
}

/**
 * 防止并发执行的装饰器函数
 * 确保同一个异步函数在同一时间只执行一次
 *
 * @param func 异步函数
 * @returns 包装后的函数
 *
 * @example
 * const preventConcurrent = preventConcurrentExecution(async (id: number) => {
 *   return await votePost(id, 1)
 * })
 *
 * preventConcurrent(1) // 执行
 * preventConcurrent(1) // 被阻止，返回第一个调用的 Promise
 */
export function preventConcurrentExecution<T extends (...args: any[]) => Promise<any>>(
  func: T
): (...args: Parameters<T>) => Promise<ReturnType<T>> {
  let isExecuting = false
  let pendingPromise: Promise<ReturnType<T>> | null = null

  return async function wrapped(...args: Parameters<T>): Promise<ReturnType<T>> {
    // 如果正在执行，返回之前的 Promise
    if (isExecuting && pendingPromise) {
      return pendingPromise
    }

    isExecuting = true
    pendingPromise = (async () => {
      try {
        const result = await func(...args)
        return result
      } finally {
        isExecuting = false
        pendingPromise = null
      }
    })()

    return pendingPromise
  }
}

/**
 * 按参数键控制并发的装饰器
 * 针对不同的参数可以并发执行，但相同参数不会并发
 *
 * @param func 异步函数
 * @param getKey 从参数中提取唯一键的函数
 * @returns 包装后的函数
 *
 * @example
 * const preventConcurrentById = preventConcurrentExecutionByKey(
 *   async (id: number, voteType: number) => {
 *     return await votePost(id, voteType)
 *   },
 *   (id) => `post-${id}`
 * )
 *
 * preventConcurrentById(1, 1) // 执行
 * preventConcurrentById(1, -1) // 被阻止 (相同 ID)
 * preventConcurrentById(2, 1) // 执行 (不同 ID)
 */
export function preventConcurrentExecutionByKey<T extends (...args: any[]) => Promise<any>>(
  func: T,
  getKey: (...args: Parameters<T>) => string
): (...args: Parameters<T>) => Promise<ReturnType<T>> {
  const executingMap = new Map<string, Promise<ReturnType<T>>>()

  return async function wrapped(...args: Parameters<T>): Promise<ReturnType<T>> {
    const key = getKey(...args)

    // 如果该键正在执行，返回之前的 Promise
    if (executingMap.has(key)) {
      return executingMap.get(key)!
    }

    const promise = (async () => {
      try {
        const result = await func(...args)
        return result
      } finally {
        executingMap.delete(key)
      }
    })()

    executingMap.set(key, promise)
    return promise
  }
}
