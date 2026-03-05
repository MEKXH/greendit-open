/**
 * 会话状态管理 Store
 * 管理私信会话列表、选中状态、WebSocket 实时消息
 */

import { ref } from 'vue'
import { defineStore } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import type { Conversation, Message, User as UserType } from '@/types/entities'
import { getConversations as getConversationsApi, markConversationAsRead } from '@/api'
import { storeLogger } from '@/utils/logger'
import { MessageType, type WSMessage, useWebSocket } from '@/utils/websocket'

export const useConversationStore = defineStore('conversation', () => {
  const authStore = useAuthStore()
  const { subscribe } = useWebSocket()

  // 状态
  const conversations = ref<any[]>([])
  const isLoadingConversations = ref(true)
  const selectedConversationId = ref<number | null>(null)

  // WebSocket 订阅管理
  let isWebSocketSubscribed = false
  let wsUnsubscribe: (() => void) | null = null
  let wsRevokeUnsubscribe: (() => void) | null = null

  // 本地存储
  const CONVERSATIONS_STORAGE_KEY = 'conversations_cache'
  const CACHE_EXPIRY_TIME = 5 * 60 * 1000

  const saveConversationsToStorage = (convs: Conversation[]) => {
    try {
      localStorage.setItem(CONVERSATIONS_STORAGE_KEY, JSON.stringify({
        conversations: convs,
        timestamp: Date.now(),
        userId: authStore.user?.id
      }))
    } catch (error) {
      storeLogger.error('Failed to save conversations to storage')
    }
  }

  const loadConversationsFromStorage = (): Conversation[] | null => {
    try {
      const cachedData = localStorage.getItem(CONVERSATIONS_STORAGE_KEY)
      if (!cachedData) return null

      const cacheData = JSON.parse(cachedData)
      const isExpired = Date.now() - cacheData.timestamp > CACHE_EXPIRY_TIME
      const isDifferentUser = cacheData.userId !== authStore.user?.id

      if (isExpired || isDifferentUser) {
        localStorage.removeItem(CONVERSATIONS_STORAGE_KEY)
        return null
      }

      return cacheData.conversations || []
    } catch {
      localStorage.removeItem(CONVERSATIONS_STORAGE_KEY)
      return null
    }
  }

  // 处理实时消息
  const handleRealtimeMessage = (wsMessage: WSMessage) => {
    if (!authStore.user || wsMessage.type !== MessageType.CHAT) return

    const isFromMe = wsMessage.from === authStore.user.id
    const isToMe = wsMessage.to === authStore.user.id
    if (!isFromMe && !isToMe) return

    const otherUserId = isFromMe ? wsMessage.to! : wsMessage.from!
    let conversation = conversations.value.find(c => c.id === otherUserId)

    if (conversation) {
      const getMessageTime = () => {
        try {
          if (wsMessage.timestamp) {
            const timestamp = typeof wsMessage.timestamp === 'string'
              ? parseInt(wsMessage.timestamp, 10)
              : wsMessage.timestamp
            if (!isNaN(timestamp) && timestamp > 0) {
              return new Date(timestamp).toISOString()
            }
          }
          if (wsMessage.data?.created_at || wsMessage.data?.timestamp) {
            const dataTime = wsMessage.data.created_at || wsMessage.data.timestamp
            const parsedTime = new Date(dataTime).getTime()
            if (!isNaN(parsedTime) && parsedTime > 0) {
              return new Date(parsedTime).toISOString()
            }
          }
          return new Date().toISOString()
        } catch {
          return new Date().toISOString()
        }
      }

      const newMessage: Message = {
        id: wsMessage.message_id || wsMessage.data?.message_id || Date.now(),
        content: wsMessage.content || '',
        sender: isFromMe ? authStore.user! : conversation.user!,
        receiver: isFromMe ? conversation.user! : authStore.user!,
        conversationId: wsMessage.data?.conversation_id || otherUserId,
        is_read: false,
        created_at: getMessageTime(),
        updated_at: getMessageTime()
      }

      conversation.last_message = newMessage
      conversation.updated_at = getMessageTime()

      if (isToMe && selectedConversationId.value !== otherUserId) {
        conversation.unread_count = (conversation.unread_count || 0) + 1
      }

      conversations.value = [
        conversation,
        ...conversations.value.filter(c => c.id !== otherUserId)
      ]

      saveConversationsToStorage(conversations.value)
    } else {
      setTimeout(() => { loadConversations() }, 1000)
    }
  }

  // 处理撤回消息
  const handleRevokeMessage = (wsMessage: WSMessage) => {
    if (!authStore.user) return
    const messageId = wsMessage.message_id || wsMessage.data?.message_id
    if (!messageId) return

    // Update conversation's last message if it matches
    for (const conversation of conversations.value) {
      if (conversation.last_message && conversation.last_message.id === messageId) {
        conversation.last_message.is_revoked = true
        conversation.last_message.content = '消息已撤回'
        break
      }
    }
  }

  // 获取对话中的另一个参与者
  const getOtherParticipant = (conversation: Conversation): UserType | undefined => {
    if (!authStore.user || !conversation.participants || conversation.participants.length === 0) return undefined
    return conversation.participants.find(p => p.id !== authStore.user!.id) || conversation.participants[0]
  }

  // 加载对话列表
  const loadConversations = async () => {
    try {
      isLoadingConversations.value = true

      const cachedConversations = loadConversationsFromStorage()
      if (cachedConversations) {
        conversations.value = cachedConversations
      }

      const conversationsResponse = await getConversationsApi({ page: 1, page_size: 50 })
      const conversationsData: any[] = Array.isArray(conversationsResponse.data) ? conversationsResponse.data : []

      const serverConversations = conversationsData.map((conv: any) => {
        const isCurrentUser1 = conv.user1_id === authStore.user!.id
        const otherUser = isCurrentUser1 ? conv.user2 : conv.user1
        const otherUserId = isCurrentUser1 ? conv.user2_id : conv.user1_id
        const serverUnreadCount = isCurrentUser1 ? conv.user1_unread_count : conv.user2_unread_count

        const localConversation = conversations.value.find(c => c.id === otherUserId)
        const preserveLocalUnreadCount = localConversation &&
          selectedConversationId.value === otherUserId &&
          localConversation.unread_count === 0

        const lastMessage = conv.last_message_content
          ? {
            id: 0,
            content: conv.last_message_content,
            sender: null as any,
            receiver: null as any,
            conversationId: conv.id,
            is_read: false,
            created_at: conv.last_message_time,
            updated_at: conv.last_message_time
          }
          : null

        if (lastMessage) {
          lastMessage.sender = conv.user1.id === otherUserId ? conv.user2 : conv.user1
          lastMessage.receiver = otherUser
        }

        return {
          id: otherUserId,
          conversation_db_id: conv.id,
          participants: [authStore.user!, otherUser],
          user: otherUser,
          last_message: lastMessage,
          unread_count: preserveLocalUnreadCount ? 0 : serverUnreadCount,
          created_at: conv.created_at,
          updated_at: conv.updated_at
        }
      })

      conversations.value = serverConversations as any
      saveConversationsToStorage(serverConversations as any)

      // 订阅 WebSocket（仅一次）
      if (!isWebSocketSubscribed) {
        isWebSocketSubscribed = true
        wsUnsubscribe = subscribe(MessageType.CHAT, handleRealtimeMessage)
        wsRevokeUnsubscribe = subscribe(MessageType.REVOKE, handleRevokeMessage)
      }
    } catch (error) {
      storeLogger.error('Failed to load conversations')
      conversations.value = []
    } finally {
      isLoadingConversations.value = false
    }
  }

  // 选择对话
  const selectConversation = async (conversationId: number) => {
    if (selectedConversationId.value === conversationId) return

    selectedConversationId.value = conversationId

    try {
      const conversation = conversations.value.find(c => c.id === conversationId)
      if (conversation && conversation.unread_count > 0) {
        try {
          const response = await markConversationAsRead(conversationId)
          if (response.code === 200) {
            conversation.unread_count = 0
          } else {
            conversation.unread_count = 0
          }
        } catch {
          conversation.unread_count = 0
        }
      }
    } catch (error) {
      storeLogger.error('Failed to mark messages as read')
    }
  }

  // 处理消息发送
  const handleMessageSent = (message: Message) => {
    let conversation = conversations.value.find(c => {
      const otherUser = getOtherParticipant(c)
      return otherUser?.id === message.receiver.id || otherUser?.id === message.sender.id
    })

    if (conversation) {
      conversation.last_message = message
      conversation.updated_at = message.created_at
      conversations.value = [
        conversation,
        ...conversations.value.filter(c => c.id !== conversation!.id)
      ]
    } else {
      const otherUser = message.sender.id === authStore.user!.id ? message.receiver : message.sender
      conversation = {
        id: otherUser.id,
        participants: [authStore.user!, otherUser],
        user: otherUser,
        last_message: message,
        unread_count: 0,
        created_at: message.created_at,
        updated_at: message.created_at
      }
      conversations.value.unshift(conversation)
    }

    saveConversationsToStorage(conversations.value)

    const otherUser = getOtherParticipant(conversation)
    if (otherUser?.username === '丰川祥子') {
      try {
        localStorage.setItem('customer_service_conversation', JSON.stringify(conversation))
      } catch { /* ignore */ }
    }
  }

  // 删除对话
  const deleteConversation = async (conversationId: number) => {
    const conversation = conversations.value.find(c => c.id === conversationId)
    if (!conversation) return

    conversations.value = conversations.value.filter(c => c.id !== conversationId)
    localStorage.removeItem('customer_service_conversation')

    if (selectedConversationId.value === conversationId) {
      selectedConversationId.value = null
    }
  }

  // 清理（登出时调用）
  const $dispose = () => {
    if (wsUnsubscribe) {
      wsUnsubscribe()
      wsUnsubscribe = null
    }
    if (wsRevokeUnsubscribe) {
      wsRevokeUnsubscribe()
      wsRevokeUnsubscribe = null
    }
    isWebSocketSubscribed = false
    conversations.value = []
    selectedConversationId.value = null
  }

  return {
    conversations,
    isLoadingConversations,
    selectedConversationId,
    getOtherParticipant,
    loadConversations,
    selectConversation,
    handleMessageSent,
    deleteConversation,
    $dispose
  }
})
