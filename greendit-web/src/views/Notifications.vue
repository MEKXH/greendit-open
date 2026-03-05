<template>
  <div class="max-w-4xl mx-auto space-y-4">
    <!-- 页面标题栏 -->
    <div class="bg-card rounded-lg shadow-sm border border-border p-4">
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center">
            <Bell class="w-5 h-5 text-primary" />
          </div>
          <div>
            <h1 class="text-lg sm:text-xl font-bold text-foreground">通知中心</h1>
            <p class="text-xs text-muted-foreground">
              {{ unreadCount > 0 ? `${unreadCount} 条未读` : '暂无未读通知' }}
            </p>
          </div>
        </div>
        <div class="flex items-center space-x-2">
          <Button variant="outline" size="sm" @click="handleMarkAllAsRead" :disabled="unreadCount === 0"
            class="text-xs">
            {{ markingAllAsRead ? '标记中...' : '全部已读' }}
          </Button>
          <Select v-model="activeFilter" @update:model-value="(val) => setFilter(val as string)">
            <SelectTrigger class="w-auto h-8 text-xs border-border gap-1.5">
              <Filter class="w-3.5 h-3.5" />
              <SelectValue placeholder="筛选" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部通知</SelectItem>
              <SelectItem value="unread">
                未读通知
                <span v-if="unreadCount > 0" class="ml-1 text-primary">({{ unreadCount }})</span>
              </SelectItem>
              <SelectItem value="new_comment">新评论</SelectItem>
              <SelectItem value="post_vote">投票通知</SelectItem>
              <SelectItem value="system">系统消息</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>

    <!-- 通知统计 -->
    <div class="bg-card rounded-lg shadow-sm border border-border p-4">
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div class="text-center p-2">
          <p class="text-lg font-bold text-foreground">{{ notificationStats?.total_notifications ?? '-' }}</p>
          <p class="text-xs text-muted-foreground">总通知</p>
        </div>
        <div class="text-center p-2">
          <p class="text-lg font-bold text-green-600">{{ notificationStats?.unread_notifications ?? '-' }}</p>
          <p class="text-xs text-muted-foreground">未读</p>
        </div>
        <div class="text-center p-2">
          <p class="text-lg font-bold text-blue-600">{{ notificationStats?.notifications_by_type?.new_comment ?? 0 }}
          </p>
          <p class="text-xs text-muted-foreground">评论通知</p>
        </div>
        <div class="text-center p-2">
          <p class="text-lg font-bold text-orange-600">{{ notificationStats?.notifications_by_type?.post_vote ?? 0 }}
          </p>
          <p class="text-xs text-muted-foreground">投票通知</p>
        </div>
      </div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="space-y-3">
      <div v-for="i in 5" :key="i" class="animate-pulse">
        <div class="bg-card rounded-lg border border-border p-4">
          <div class="flex items-start gap-3">
            <div class="w-10 h-10 bg-gray-200 dark:bg-muted rounded-full"></div>
            <div class="flex-1 space-y-2">
              <div class="h-4 bg-gray-200 dark:bg-muted rounded w-3/4"></div>
              <div class="h-3 bg-gray-200 dark:bg-muted rounded w-1/2"></div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 空状态 -->
    <div v-else-if="filteredNotifications.length === 0" class="bg-card rounded-lg shadow-sm border border-border">
      <div class="text-center py-12 px-4">
        <div class="w-16 h-16 bg-muted rounded-full flex items-center justify-center mx-auto mb-4">
          <Bell class="w-8 h-8 text-gray-400 dark:text-muted-foreground" />
        </div>
        <h3 class="text-base font-medium text-foreground mb-2">暂无通知</h3>
        <p class="text-sm text-muted-foreground">
          {{ activeFilter === 'unread' ? '没有未读通知' : '还没有收到任何通知' }}
        </p>
      </div>
    </div>

    <!-- 通知列表 -->
    <div v-else class="space-y-3">
      <NotificationItem v-for="notification in filteredNotifications" :key="notification.id"
        :notification="notification" @mark-read="handleMarkAsRead" @delete="handleDelete"
        @click="handleNotificationClick" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useRouter } from 'vue-router'
import { Bell, Filter } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import NotificationItem from '@/components/notification/NotificationItem.vue'
import { useNotificationStore } from '@/stores/notification'
import type { Notification } from '@/stores/notification'
import { getNotificationStats } from '@/api/notification'
import type { NotificationStatsResponse } from '@/types/api'

const router = useRouter()

// 使用通知 store - 单一数据源
const notificationStore = useNotificationStore()

// 使用 storeToRefs 保持状态的响应式
const { notifications, unreadCount, loading } = storeToRefs(notificationStore)

// 方法可以直接解构
const { markAsRead, markAllAsRead, deleteNotification } = notificationStore


const markingAllAsRead = ref(false)
const activeFilter = ref<string>('all')
const notificationStats = ref<NotificationStatsResponse | null>(null)

// 加载通知统计
const loadStats = async () => {
  try {
    notificationStats.value = await getNotificationStats()
  } catch (error) {
    console.error('Failed to load notification stats:', error)
  }
}

onMounted(() => {
  loadStats()
})

// 过滤通知 - 适配新的数据结构
const filteredNotifications = computed(() => {
  let filtered = [...notifications.value]

  if (activeFilter.value === 'unread') {
    filtered = filtered.filter((n: Notification) => !n.isRead)
  } else if (activeFilter.value !== 'all') {
    filtered = filtered.filter((n: Notification) => n.type === activeFilter.value)
  }

  return filtered.sort((a: Notification, b: Notification) =>
    new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
  )
})




const handleMarkAsRead = async (notificationId: string) => {
  await markAsRead(notificationId)
}

const handleMarkAllAsRead = async () => {
  markingAllAsRead.value = true
  try {
    await markAllAsRead()
  } finally {
    markingAllAsRead.value = false
  }
}

const handleDelete = async (notificationId: string) => {
  await deleteNotification(notificationId)
}

const setFilter = (newFilter: string) => {
  activeFilter.value = newFilter
}

const handleNotificationClick = (notification: Notification) => {
  // 自动标记为已读
  if (!notification.isRead) {
    handleMarkAsRead(notification.id)
  }

  // 根据通知类型跳转到相关页面
  if (notification.relatedUrl) {
    router.push(notification.relatedUrl)
  } else if (notification.relatedPost) {
    router.push(`/posts/${notification.relatedPost.id}`)
  }
}

// Notifications 页面不再需要任何初始化逻辑
// 统一由 App.vue 负责通知系统的初始化
</script>