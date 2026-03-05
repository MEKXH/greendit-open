import { ref, nextTick } from 'vue'

export function usePerformanceOptimization() {
  const rafId = ref<number | undefined>()
  const isReducedMotion = ref(false)

  // 检查用户是否偏好减少动画
  let reducedMotionQuery: MediaQueryList | null = null
  let reducedMotionHandler: ((e: MediaQueryListEvent) => void) | null = null

  const checkReducedMotion = () => {
    reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    isReducedMotion.value = reducedMotionQuery.matches

    reducedMotionHandler = (e) => {
      isReducedMotion.value = e.matches
    }
    reducedMotionQuery.addEventListener('change', reducedMotionHandler)
  }

  // 节流函数
  const throttle = <T extends (...args: any[]) => any>(
    func: T,
    wait: number
  ): ((...args: Parameters<T>) => void) => {
    let timeout: any = null
    let previous = 0

    return (...args: Parameters<T>) => {
      const now = Date.now()
      const remaining = wait - (now - previous)

      if (remaining <= 0 || remaining > wait) {
        if (timeout) {
          clearTimeout(timeout)
          timeout = null
        }
        previous = now
        func(...args)
      } else if (!timeout) {
        timeout = setTimeout(() => {
          previous = Date.now()
          timeout = null
          func(...args)
        }, remaining)
      }
    }
  }

  // 防抖函数
  const debounce = <T extends (...args: any[]) => any>(
    func: T,
    wait: number
  ): ((...args: Parameters<T>) => void) => {
    let timeout: any = null

    return (...args: Parameters<T>) => {
      if (timeout) clearTimeout(timeout)
      timeout = setTimeout(() => func(...args), wait)
    }
  }

  // 优化的滚动监听
  const onScroll = (callback: () => void, options = { throttleMs: 16 }) => {
    const throttledCallback = throttle(callback, options.throttleMs)

    window.addEventListener('scroll', throttledCallback, { passive: true })

    return () => {
      window.removeEventListener('scroll', throttledCallback)
    }
  }

  // 优化的resize监听
  const onResize = (callback: () => void, options = { debounceMs: 150 }) => {
    const debouncedCallback = debounce(callback, options.debounceMs)

    window.addEventListener('resize', debouncedCallback)

    return () => {
      window.removeEventListener('resize', debouncedCallback)
    }
  }

  // 优化的动画执行
  const animateWithRAF = (callback: () => void) => {
    if (isReducedMotion.value) {
      // 如果用户偏好减少动画，直接执行最终状态
      callback()
      return
    }

    rafId.value = requestAnimationFrame(callback)
  }

  // 批量DOM操作
  const batchDOMUpdates = async (updates: (() => void)[]) => {
    await nextTick()
    updates.forEach(update => update())
  }

  // 交集观察器用于懒加载动画
  const createIntersectionObserver = (
    callback: (entries: IntersectionObserverEntry[]) => void,
    options = { threshold: 0.1, rootMargin: '50px' }
  ) => {
    if (!('IntersectionObserver' in window)) {
      // 降级处理
      setTimeout(() => callback([]), 100)
      return { disconnect: () => { } }
    }

    return new IntersectionObserver(callback, options)
  }

  // 性能配置
  const configurePerformance = () => {
    // 针对移动设备的优化
    if (/Mobi|Android/i.test(navigator.userAgent)) {
      // 移动设备优化
      document.documentElement.style.setProperty('--animation-speed', '1.5s')
    }
  }


  // 清理函数
  const cleanup = () => {
    if (rafId.value) {
      cancelAnimationFrame(rafId.value)
    }
    if (reducedMotionQuery && reducedMotionHandler) {
      reducedMotionQuery.removeEventListener('change', reducedMotionHandler)
      reducedMotionQuery = null
      reducedMotionHandler = null
    }
  }

  // 初始化性能优化
  const initPerformanceOptimization = () => {
    checkReducedMotion()
    configurePerformance()
  }

  // 注意：在组件中使用此 composable 时，请在组件的 onBeforeUnmount 中调用 cleanup() 以清理资源
  // onBeforeUnmount(() => {
  //   cleanup()
  // })

  return {
    isReducedMotion,
    throttle,
    debounce,
    onScroll,
    onResize,
    animateWithRAF,
    batchDOMUpdates,
    createIntersectionObserver,
    configurePerformance,
    initPerformanceOptimization,
    cleanup
  }
}