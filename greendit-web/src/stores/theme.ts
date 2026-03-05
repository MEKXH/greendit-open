import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export type Theme = 'light' | 'dark' | 'auto'

export const useThemeStore = defineStore('theme', () => {
  // 主题设置
  const theme = ref<Theme>('auto')

  // 缓存 media query 和监听器引用，便于清理
  let mediaQuery: MediaQueryList | null = null
  let mediaQueryHandler: (() => void) | null = null

  // 当前实际应用的主题
  const currentTheme = computed(() => {
    if (theme.value === 'auto') {
      return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    }
    return theme.value
  })

  // 初始化主题
  const initializeTheme = () => {
    // 从localStorage获取保存的主题设置
    const savedTheme = localStorage.getItem('theme') as Theme
    if (savedTheme && ['light', 'dark', 'auto'].includes(savedTheme)) {
      theme.value = savedTheme
    }

    // 应用主题
    applyTheme()

    // 清理旧监听器
    if (mediaQuery && mediaQueryHandler) {
      mediaQuery.removeEventListener('change', mediaQueryHandler)
    }

    // 监听系统主题变化（仅在auto模式下）
    mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQueryHandler = () => {
      if (theme.value === 'auto') {
        applyTheme()
      }
    }
    mediaQuery.addEventListener('change', mediaQueryHandler)
  }

  // 应用主题到DOM
  const applyTheme = () => {
    const root = document.documentElement

    if (currentTheme.value === 'dark') {
      root.classList.add('dark')
    } else {
      root.classList.remove('dark')
    }
  }

  // 设置主题
  const setTheme = (newTheme: Theme) => {
    theme.value = newTheme
    localStorage.setItem('theme', newTheme)
    applyTheme()
  }

  // 清理资源
  const $dispose = () => {
    if (mediaQuery && mediaQueryHandler) {
      mediaQuery.removeEventListener('change', mediaQueryHandler)
      mediaQuery = null
      mediaQueryHandler = null
    }
  }

  return {
    theme,
    currentTheme,
    initializeTheme,
    setTheme,
    $dispose,
  }
})