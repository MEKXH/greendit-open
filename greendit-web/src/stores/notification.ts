/**
 * 通知状态管理 Store
 * 管理通知数据的获取、更新、WebSocket 实时推送
 */

import { ref, computed } from 'vue'
import { defineStore } from 'pinia'
import { notificationApi } from '@/api/notification'
import { useWebSocket, MessageType, type WSMessage } from '@/utils/websocket'
import { storeLogger } from '@/utils/logger'
import type { NotificationResponse, NotificationListParams } from '@/types/api'

export interface Notification {
  id: string
  type: 'comment' | 'vote' | 'system'
  title: string
  content: string
  isRead: boolean
  createdAt: string
  priority?: number
  relatedUrl?: string
  relatedUser?: {
    id: string
    username: string
    avatar?: string
  }
  relatedPost?: {
    id: string
    title: string
  }
}

export const useNotificationStore = defineStore('notification', () => {
  // WebSocket
  const { isConnected, connect, subscribe } = useWebSocket()

  // 防重复初始化
  let initialized = false
  const initializationPromise = ref<Promise<void> | null>(null)

  // 原始 API 数据
  const rawNotifications = ref<NotificationResponse[]>([])
  const rawUnreadCount = ref(0)
  const currentPage = ref(1)
  const pageLimit = 20
  const hasMore = ref(true)

  // Store 对外暴露的状态
  const loading = ref(false)

  // 转换 API 数据 → Store Notification 格式
  const transformNotification = (apiNotification: NotificationResponse): Notification => {
    let relatedUrl: string | undefined
    let relatedPost: { id: string; title: string } | undefined

    if (apiNotification.related_post_id) {
      relatedUrl = `/posts/${apiNotification.related_post_id}`
      relatedPost = { id: apiNotification.related_post_id.toString(), title: '相关帖子' }
    }

    if (apiNotification.related_comment_id) {
      const metadata = apiNotification.metadata
      const postId = metadata?.post_id || apiNotification.related_post_id
      if (postId) {
        relatedUrl = `/posts/${postId}#comment-${apiNotification.related_comment_id}`
      }
    }

    let type: 'comment' | 'vote' | 'system' = 'system'
    if (apiNotification.type === 'new_comment' || apiNotification.type === 'comment_vote') {
      type = 'comment'
    } else if (apiNotification.type === 'post_vote') {
      type = 'vote'
    }

    return {
      id: apiNotification.id.toString(),
      type,
      title: apiNotification.title,
      content: apiNotification.content,
      isRead: apiNotification.is_read,
      createdAt: apiNotification.created_at,
      priority: apiNotification.priority,
      relatedUrl,
      relatedPost
    }
  }

  // 计算属性
  const notifications = computed(() => rawNotifications.value.map(transformNotification))
  const unreadCount = computed(() => rawNotifications.value.filter(n => !n.is_read).length)
  const unreadNotifications = computed(() => notifications.value.filter(n => !n.isRead))

  // =================== API 操作 ===================

  const fetchNotifications = async (params?: NotificationListParams, reset = false) => {
    if (loading.value && !reset) return

    loading.value = true
    try {
      const queryParams = {
        page: reset ? 1 : currentPage.value,
        limit: pageLimit,
        ...params
      }

      const response = await notificationApi.getNotifications(queryParams)

      if (response.code === 200) {
        if (reset) {
          rawNotifications.value = response.data
          currentPage.value = 1
        } else {
          rawNotifications.value.push(...response.data)
        }

        if (response.pagination) {
          hasMore.value = response.pagination.has_next
          currentPage.value = response.pagination.page
        }
      }
    } catch (err) {
      storeLogger.error('Failed to fetch notifications')
    } finally {
      loading.value = false
    }
  }

  const fetchUnreadCount = async () => {
    try {
      const response = await notificationApi.getUnreadCount()
      rawUnreadCount.value = response.unread_count
    } catch {
      // ignore
    }
  }

  // =================== 用户操作（带乐观更新） ===================

  const markAsRead = async (notificationId: string) => {
    const numId = parseInt(notificationId)
    if (numId > 4294967295 || numId <= 0) return

    const raw = rawNotifications.value.find(n => n.id === numId)
    if (!raw || raw.is_read) return

    // 乐观更新
    raw.is_read = true
    raw.read_at = new Date().toISOString()

    try {
      await notificationApi.markAsRead(numId)
    } catch {
      // 回滚
      raw.is_read = false
      raw.read_at = undefined
      storeLogger.error('Failed to mark notification as read')
    }
  }

  const markAllAsRead = async () => {
    const unreadRaw = rawNotifications.value.filter(n => !n.is_read)
    if (unreadRaw.length === 0) return

    // 乐观更新
    unreadRaw.forEach(n => {
      n.is_read = true
      n.read_at = new Date().toISOString()
    })

    try {
      await notificationApi.markAllAsRead()
    } catch {
      // 回滚
      unreadRaw.forEach(n => {
        n.is_read = false
        n.read_at = undefined
      })
      storeLogger.error('Failed to mark all notifications as read')
    }
  }

  const deleteNotification = async (notificationId: string) => {
    const numId = parseInt(notificationId)
    const index = rawNotifications.value.findIndex(n => n.id === numId)
    if (index === -1) return

    // 乐观删除
    const [deleted] = rawNotifications.value.splice(index, 1)

    // 无效 ID（WebSocket 临时通知）不调用 API
    if (numId > 4294967295 || numId <= 0) return

    try {
      await notificationApi.delete(numId)
    } catch {
      // 回滚
      rawNotifications.value.splice(index, 0, deleted!)
      storeLogger.error('Failed to delete notification')
    }
  }

  // =================== WebSocket ===================

  let wsUnsubscribe: (() => void) | null = null

  const handleWebSocketMessage = (message: WSMessage) => {
    if (message.type !== MessageType.NOTIFICATION) return

    // 跳过 WebSocket 内部连接/断开状态消息，不作为用户通知显示
    const data = message.data || {}
    if (data.status === 'connected' || data.status === 'disconnected') return
    let notificationId = data.notification_id
    if (!notificationId || notificationId <= 0) {
      notificationId = Date.now()
    }

    const newNotification: NotificationResponse = {
      id: notificationId,
      title: data.title || '新通知',
      content: message.content || data.content || '',
      type: data.type || 'system',
      is_read: false,
      created_at: new Date(data.created_at || message.timestamp).toISOString(),
      priority: data.priority,
      metadata: data,
      related_post_id: data.related_post_id,
      related_comment_id: data.related_comment_id
    }

    rawNotifications.value.unshift(newNotification)

    // 浏览器通知
    if (typeof window !== 'undefined' && 'Notification' in window && Notification.permission === 'granted') {
      new Notification(newNotification.title, {
        body: newNotification.content,
        icon: '/favicon.svg',
        tag: `notification-${newNotification.id}`
      })
    }
  }

  const subscribeToWebSocketNotifications = () => {
    if (wsUnsubscribe) wsUnsubscribe()
    wsUnsubscribe = subscribe(MessageType.NOTIFICATION, handleWebSocketMessage)
  }

  const unsubscribeFromWebSocketNotifications = () => {
    if (wsUnsubscribe) {
      wsUnsubscribe()
      wsUnsubscribe = null
    }
  }

  // =================== 初始化 & 清理 ===================

  const initialize = async () => {
    if (initialized) return
    if (initializationPromise.value) return initializationPromise.value

    const promise = (async () => {
      // 请求浏览器通知权限
      if (typeof window !== 'undefined' && 'Notification' in window && Notification.permission === 'default') {
        await Notification.requestPermission()
      }

      // 连接 WebSocket
      if (!isConnected()) {
        try {
          await connect()
        } catch {
          storeLogger.error('WebSocket connection failed')
        }
      }

      // 加载初始数据
      await Promise.all([
        fetchNotifications(undefined, true),
        fetchUnreadCount()
      ])

      initialized = true
      storeLogger.info('Notification store initialized')
    })()

    initializationPromise.value = promise
    try {
      await promise
    } finally {
      initializationPromise.value = null
    }
  }

  const cleanup = () => {
    unsubscribeFromWebSocketNotifications()
    initialized = false
    initializationPromise.value = null
    rawNotifications.value = []
  }

  return {
    // 状态
    notifications,
    loading,
    unreadCount,
    unreadNotifications,

    // 核心方法
    initialize,
    cleanup,

    // 操作方法
    markAsRead,
    markAllAsRead,
    deleteNotification,

    // WebSocket
    subscribeToWebSocketNotifications,
    unsubscribeFromWebSocketNotifications
  }
})
