<template>
  <TooltipProvider>
    <router-view />
    <Toaster />
  </TooltipProvider>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { TooltipProvider } from '@/components/ui/tooltip'
import { Toaster } from '@/components/ui/sonner'
import { useThemeStore } from '@/stores/theme'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'

const themeStore = useThemeStore()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()

onMounted(async () => {
  // 初始化主题
  themeStore.initializeTheme()

  // 等待 main.ts 中的初始化完成
  await new Promise(resolve => {
    const checkAuth = setInterval(() => {
      if (authStore.user || !localStorage.getItem('auth_access_token')) {
        clearInterval(checkAuth)
        resolve(true)
      }
    }, 50)
    // 超时保护
    setTimeout(() => {
      clearInterval(checkAuth)
      resolve(true)
    }, 2000)
  })

  // 如果用户已登录，初始化通知系统
  if (authStore.isAuthenticated) {
    try {
      // 初始化通知数据（从 API 获取）
      await notificationStore.initialize()

      // 设置 WebSocket 订阅以接收实时通知
      notificationStore.subscribeToWebSocketNotifications()

      console.log('通知系统初始化完成')
    } catch (error) {
      console.error('通知系统初始化失败:', error)
    }
  }
})

onUnmounted(() => {
  // 清理WebSocket订阅
  notificationStore.unsubscribeFromWebSocketNotifications()
})
</script>
