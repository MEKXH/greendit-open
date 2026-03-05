import { ref, onMounted, onUnmounted } from 'vue'

export function useMobile() {
  const isMobile = ref(false)
  const isTablet = ref(false)
  const isDesktop = ref(false)

  const checkDevice = () => {
    const width = window.innerWidth
    isMobile.value = width < 768
    isTablet.value = width >= 768 && width < 1024
    isDesktop.value = width >= 1024
  }

  onMounted(() => {
    checkDevice()
    window.addEventListener('resize', checkDevice)
  })

  onUnmounted(() => {
    window.removeEventListener('resize', checkDevice)
  })

  return {
    isMobile,
    isTablet,
    isDesktop
  }
}

export function useTouch() {
  const isTouchDevice = ref(false)

  onMounted(() => {
    isTouchDevice.value = 'ontouchstart' in window || navigator.maxTouchPoints > 0
  })

  return {
    isTouchDevice
  }
}

export function useViewportHeight() {
  const viewportHeight = ref(window.innerHeight)

  const updateHeight = () => {
    viewportHeight.value = window.innerHeight
  }

  onMounted(() => {
    updateHeight()
    window.addEventListener('resize', updateHeight)
    window.addEventListener('orientationchange', updateHeight)
  })

  onUnmounted(() => {
    window.removeEventListener('resize', updateHeight)
    window.removeEventListener('orientationchange', updateHeight)
  })

  return {
    viewportHeight
  }
}