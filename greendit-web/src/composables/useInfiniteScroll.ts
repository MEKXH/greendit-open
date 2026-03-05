import { ref, onMounted, onUnmounted, watch } from 'vue'

export interface InfiniteScrollOptions {
  root?: HTMLElement | null
  rootMargin?: string
  threshold?: number | number[]
}

export function useInfiniteScroll(
  callback: () => boolean | void | Promise<boolean | void>,
  options: InfiniteScrollOptions = {}
) {
  const target = ref<HTMLElement | null>(null)
  let observer: IntersectionObserver | null = null
  let isHandling = false

  const {
    root = null,
    rootMargin = '800px', // Start loading 800px before reaching the bottom
    threshold = 0.1,
  } = options

  const cleanup = () => {
    if (observer) {
      observer.disconnect()
      observer = null
    }
  }

  onMounted(() => {
    // If IntersectionObserver is not supported, we might want to fallback or just do nothing
    if (!window.IntersectionObserver) return

    observer = new IntersectionObserver(async (entries) => {
      const entry = entries[0]
      if (!entry || !entry.isIntersecting || isHandling) return

      isHandling = true
      let shouldRearm = false

      try {
        const result = await callback()
        // Re-arm observer only when caller reports it actually loaded more data.
        shouldRearm = result === true
      } finally {
        isHandling = false
      }

      // If sentinel remains intersecting after appending items, reset observation
      // so IntersectionObserver can emit the next intersection transition.
      if (shouldRearm && observer && target.value) {
        observer.unobserve(target.value)
        requestAnimationFrame(() => {
          if (observer && target.value) {
            observer.observe(target.value)
          }
        })
      }
    }, {
      root,
      rootMargin,
      threshold,
    })

    if (target.value) {
      observer.observe(target.value)
    }
  })

  // Watch for target changes (e.g. when v-if toggles)
  watch(target, (el) => {
    if (!observer) return
    
    // Disconnect previous observation
    observer.disconnect()
    
    // Observe new element if it exists
    if (el) {
      observer.observe(el)
    }
  })

  onUnmounted(() => {
    cleanup()
  })

  // Expose a way to re-observe if check element changes (rarely needed if using v-if properly)
  const resetObserver = () => {
    if (observer) {
      observer.disconnect()
      if (target.value) {
        observer.observe(target.value)
      }
    }
  }

  return {
    target,
    resetObserver
  }
}
