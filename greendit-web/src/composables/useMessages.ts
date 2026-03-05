import { ref, computed, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Message, User as UserType } from '@/types/entities'
import type { MessageResponse } from '@/types/api'
import { getConversation, sendRealtimeMessage } from '@/api/message'
import { componentLogger } from '@/utils/logger'

export function useMessages(conversationId: number, otherUser: UserType) {
  const authStore = useAuthStore()

  const messages = ref<Message[]>([])
  const isLoadingMessages = ref(true)
  const isLoadingMore = ref(false)
  const isSendingMessage = ref(false)
  const hasMore = ref(false)
  const errorMessage = ref('')
  const currentPage = ref(1)
  const pageSize = 20

  // 错误消息自动清除定时器
  let errorTimer: ReturnType<typeof setTimeout> | null = null

  const clearErrorAfterDelay = () => {
    if (errorTimer) clearTimeout(errorTimer)
    errorTimer = setTimeout(() => {
      errorMessage.value = ''
      errorTimer = null
    }, 3000)
  }

  onUnmounted(() => {
    if (errorTimer) clearTimeout(errorTimer)
  })

  const currentUserId = computed(() => authStore.user?.id)

  const isNewConversation = computed(() => conversationId < 0 || conversationId > 1000000000000)

  const mapMessageResponseToEntity = (msg: MessageResponse | any): Message => {
    const isFromMe = msg.sender_id === currentUserId.value

    const senderUser = isFromMe ? authStore.user! : {
      id: msg.sender.id,
      username: msg.sender.username,
      karma: 0,
      created_at: new Date().toISOString(),
      avatar: msg.sender.avatar
    }

    const receiverUser = isFromMe ? otherUser : {
      id: msg.recipient.id,
      username: msg.recipient.username,
      karma: 0,
      created_at: new Date().toISOString(),
      avatar: msg.recipient.avatar
    }

    return {
      id: msg.id,
      content: msg.content,
      sender: senderUser,
      receiver: receiverUser,
      conversationId: conversationId,
      is_read: msg.is_read,
      created_at: msg.created_at,
      updated_at: msg.updated_at
    }
  }

  const loadMessages = async () => {
    try {
      isLoadingMessages.value = true
      messages.value = []
      errorMessage.value = ''
      currentPage.value = 1

      if (isNewConversation.value) {
        if (otherUser.username === '丰川祥子') {
          messages.value = [createWelcomeMessage()]
        } else {
          messages.value = []
        }
        hasMore.value = false

        componentLogger.info('New conversation initialized', {
          userId: String(currentUserId.value),
          action: 'new_conversation_init',
          metadata: {
            conversationId,
            otherUser: otherUser.username,
            isCustomerService: otherUser.username === '丰川祥子'
          }
        })
      } else {
        try {
          const response = await getConversation(otherUser.id, {
            page: currentPage.value,
            page_size: pageSize
          })

          const actualMessages = response.data || []
          const pagination = response.pagination

          if (Array.isArray(actualMessages) && actualMessages.length > 0) {
            messages.value = actualMessages.map(mapMessageResponseToEntity).reverse()
            hasMore.value = pagination ? pagination.has_prev : false
          } else {
            messages.value = []
            hasMore.value = false
          }

          componentLogger.info('Messages loaded', {
            userId: String(currentUserId.value),
            action: 'load_messages_success',
            metadata: {
              conversationId,
              otherUser: otherUser.username,
              count: messages.value.length,
              hasMore: hasMore.value
            }
          })
        } catch (apiError) {
          componentLogger.error('Failed to load conversation history', {
            userId: String(currentUserId.value),
            action: 'load_conversation_history_failed',
            metadata: { conversationId, otherUser: otherUser.username }
          }, apiError)

          messages.value = []
          hasMore.value = false

          if (apiError && typeof apiError === 'object' && 'response' in apiError) {
            const status = (apiError as any).response?.status
            if (status === 404) {
              componentLogger.info('Conversation not found, treating as new conversation', {
                userId: String(currentUserId.value),
                action: 'treat_as_new_conversation',
                metadata: { conversationId, otherUser: otherUser.username }
              })

              if (otherUser.username === '丰川祥子') {
                messages.value = [createWelcomeMessage()]
              }
            }
          }
        }
      }
    } catch (error) {
      componentLogger.error('Failed to load messages', {
        userId: String(currentUserId.value),
        action: 'load_messages_failed',
        metadata: { conversationId, otherUser: otherUser.username }
      }, error)

      messages.value = []
      hasMore.value = false
      errorMessage.value = '加载消息失败，请稍后重试'
      clearErrorAfterDelay()
    } finally {
      isLoadingMessages.value = false
    }
  }

  const loadMoreMessages = async () => {
    if (!hasMore.value || isLoadingMore.value) return

    try {
      isLoadingMore.value = true
      currentPage.value++

      const response = await getConversation(otherUser.id, {
        page: currentPage.value,
        page_size: pageSize
      })

      const actualMessages = response.data || []
      const pagination = response.pagination

      if (actualMessages && actualMessages.length > 0) {
        const olderMessages = actualMessages.map(mapMessageResponseToEntity).reverse()
        messages.value = [...olderMessages, ...messages.value]
        hasMore.value = pagination ? pagination.has_prev : false
      } else {
        hasMore.value = false
      }

      componentLogger.info('More messages loaded', {
        userId: String(currentUserId.value),
        action: 'load_more_messages_success',
        metadata: {
          conversationId,
          otherUser: otherUser.username,
          page: currentPage.value
        }
      })
    } catch (error) {
      componentLogger.error('Failed to load more messages', {
        userId: String(currentUserId.value),
        action: 'load_more_messages_failed',
        metadata: { conversationId, otherUser: otherUser.username }
      }, error)

      currentPage.value--
    } finally {
      isLoadingMore.value = false
    }
  }

  const sendMessage = async (content: string, onSuccess: (message: Message) => void) => {
    if (!content.trim() || isSendingMessage.value) return

    isSendingMessage.value = true
    errorMessage.value = ''

    const optimisticId = Date.now()
    const now = new Date().toISOString()

    // 乐观更新：立即将消息推入列表，避免 WebSocket 回复先于本条消息显示
    const message: Message = {
      id: optimisticId,
      content: content.trim(),
      sender: {
        id: currentUserId.value!,
        username: authStore.user!.username,
        karma: authStore.user!.karma || 0,
        created_at: authStore.user!.created_at || new Date().toISOString()
      },
      receiver: otherUser,
      conversationId: conversationId,
      is_read: false,
      created_at: now,
      updated_at: now
    }

    messages.value.push(message)
    onSuccess(message)

    try {
      await sendRealtimeMessage({
        to_user_id: otherUser.id,
        content: content.trim(),
        subject: isNewConversation.value ? '新对话' : 'Re: 对话',
        message_type: 'text'
      })

      componentLogger.info('Message sent', {
        userId: String(currentUserId.value),
        action: 'send_message_success',
        metadata: {
          conversationId: message.conversationId,
          otherUser: otherUser.username,
          messageId: message.id,
          isNewConversation: isNewConversation.value
        }
      })
    } catch (error: any) {
      // 发送失败：移除乐观消息
      messages.value = messages.value.filter(m => m.id !== optimisticId)

      componentLogger.error('Failed to send message', {
        userId: String(currentUserId.value),
        action: 'send_message_failed',
        metadata: {
          conversationId,
          content: content.substring(0, 50) + '...',
          otherUser: otherUser.username,
          error: error?.message,
          isNewConversation: isNewConversation.value
        }
      }, error)

      errorMessage.value = error?.response?.data?.message || '发送消息失败，请稍后重试'
      clearErrorAfterDelay()
    } finally {
      isSendingMessage.value = false
    }
  }

  const createWelcomeMessage = (): Message => ({
    id: -1,
    content: '您好！我是丰川祥子，很高兴为您服务。有什么可以帮助您的吗？',
    sender: otherUser,
    receiver: {
      id: currentUserId.value!,
      username: authStore.user!.username,
      karma: authStore.user?.karma || 0,
      created_at: authStore.user?.created_at || '2025-01-01T00:00:00Z'
    },
    conversationId: conversationId,
    is_read: false,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString()
  })

  return {
    messages,
    isLoadingMessages,
    isLoadingMore,
    isSendingMessage,
    hasMore,
    errorMessage,
    loadMessages,
    loadMoreMessages,
    sendMessage
  }
}

