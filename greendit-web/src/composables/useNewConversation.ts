import { ref, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Conversation, User as UserType } from '@/types/entities'
import { getUser } from '@/api'
import { componentLogger } from '@/utils/logger'

// 客服 bot 用户名（与后端 BOT_USERNAME 保持一致）
const CUSTOMER_SERVICE_USERNAME = '丰川祥子'
const CUSTOMER_SERVICE_ALIASES = ['丰川祥子', 'saki']

export function useNewConversation() {
  const authStore = useAuthStore()

  const showNewMessageDialog = ref(false)
  const isInCreateMode = ref(false)
  const newMessageRecipient = ref('')
  const isCreatingConversation = ref(false)
  const errorMessage = ref('')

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

  // 缓存的客服用户信息（从后端获取真实 ID）
  const cachedBotUser = ref<UserType | null>(null)

  // 从后端获取客服 bot 用户信息
  const fetchBotUser = async (): Promise<UserType | null> => {
    if (cachedBotUser.value) return cachedBotUser.value
    try {
      const userData = await getUser(CUSTOMER_SERVICE_USERNAME)
      if (userData) {
        cachedBotUser.value = {
          id: userData.id,
          username: userData.username,
          avatar: userData.avatar || '/saki.jpg',
          karma: userData.karma || 0,
          created_at: userData.created_at || '2025-01-01T00:00:00Z'
        }
        return cachedBotUser.value
      }
    } catch (error) {
      componentLogger.error('Failed to fetch bot user', {
        action: 'fetch_bot_user_failed'
      }, error)
    }
    // 回退：使用本地默认值
    return {
      id: -1,
      username: CUSTOMER_SERVICE_USERNAME,
      avatar: '/saki.jpg',
      karma: 0,
      created_at: '2025-01-01T00:00:00Z'
    }
  }

  const isCustomerServiceName = (name: string): boolean => {
    return CUSTOMER_SERVICE_ALIASES.some(alias => alias.toLowerCase() === name.toLowerCase())
  }

  // 创建新对话
  const createNewConversation = async (
    recipient: string,
    conversations: Conversation[],
    getOtherParticipant: (conversation: Conversation) => UserType | undefined,
    selectConversation: (id: number) => void,
    addConversation: (conversation: Conversation) => void
  ) => {
    if (!recipient || !authStore.user) return

    try {
      isCreatingConversation.value = true
      errorMessage.value = ''

      // 检查是否已存在对话
      const existingConversation = conversations.find(conversation => {
        const otherUser = getOtherParticipant(conversation)
        return otherUser?.username.toLowerCase() === recipient.toLowerCase()
      })

      if (existingConversation) {
        selectConversation(existingConversation.id)
        showNewMessageDialog.value = false
        isInCreateMode.value = false
        newMessageRecipient.value = ''
        return
      }

      // 检查是否是客服
      if (isCustomerServiceName(recipient)) {
        await createCustomerServiceConversation(
          conversations,
          getOtherParticipant,
          selectConversation,
          addConversation
        )
        showNewMessageDialog.value = false
        isInCreateMode.value = false
        newMessageRecipient.value = ''
        return
      }

      // 从后端查询用户
      const userData = await getUser(recipient)

      if (!userData) {
        errorMessage.value = '用户不存在'
        clearErrorAfterDelay()
        return
      }

      const targetUser: UserType = {
        id: userData.id,
        username: userData.username,
        avatar: userData.avatar,
        karma: userData.karma || 0,
        created_at: userData.created_at || new Date().toISOString()
      }

      // 检查是否是自己
      if (targetUser.id === authStore.user.id) {
        errorMessage.value = '不能给自己发送消息'
        clearErrorAfterDelay()
        return
      }

      // 创建新对话（使用用户ID作为对话ID）
      const newConversation: Conversation = {
        id: targetUser.id,
        participants: [
          {
            id: authStore.user.id,
            username: authStore.user.username,
            avatar: authStore.user.avatar,
            karma: authStore.user.karma || 0,
            created_at: authStore.user.created_at || '2025-01-01T00:00:00Z'
          },
          targetUser
        ],
        user: targetUser,
        last_message: {
          id: 0,
          content: '',
          sender: targetUser,
          receiver: {
            id: authStore.user.id,
            username: authStore.user.username,
            avatar: authStore.user.avatar,
            karma: authStore.user.karma || 0,
            created_at: authStore.user.created_at || '2025-01-01T00:00:00Z'
          },
          conversationId: targetUser.id,
          is_read: true,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString()
        },
        unread_count: 0,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }

      addConversation(newConversation)
      selectConversation(newConversation.id)

      // 重置状态
      newMessageRecipient.value = ''
      showNewMessageDialog.value = false
      isInCreateMode.value = false

      componentLogger.info('Conversation created', {
        userId: authStore.user ? String(authStore.user.id) : undefined,
        action: 'create_conversation_success',
        metadata: { recipient, targetUserId: targetUser.id }
      })

    } catch (error: any) {
      componentLogger.error('Failed to create conversation', {
        userId: authStore.user ? String(authStore.user.id) : undefined,
        action: 'create_conversation_failed',
        metadata: { recipient }
      }, error)

      if (error?.response?.status === 404) {
        errorMessage.value = '用户不存在'
      } else {
        errorMessage.value = '创建对话失败，请稍后重试'
      }

      clearErrorAfterDelay()
    } finally {
      isCreatingConversation.value = false
    }
  }

  // 创建客服对话
  const createCustomerServiceConversation = async (
    conversations: Conversation[],
    getOtherParticipant: (conversation: Conversation) => UserType | undefined,
    selectConversation: (id: number) => void,
    addConversation: (conversation: Conversation) => void
  ) => {
    if (!authStore.user) return

    // 检查是否已存在客服对话
    const existingConversation = conversations.find(conversation => {
      const otherUser = getOtherParticipant(conversation)
      return otherUser && isCustomerServiceName(otherUser.username)
    })

    if (existingConversation) {
      selectConversation(existingConversation.id)
      return
    }

    // 从后端获取真实 bot 用户
    const customerServiceUser = await fetchBotUser()
    if (!customerServiceUser) return

    // 使用 bot 真实 ID 作为对话 ID（与普通用户对话一致）
    const conversationId = customerServiceUser.id > 0 ? customerServiceUser.id : Date.now() + 1000000000000

    // 创建客服对话
    const customerServiceConversation: Conversation = {
      id: conversationId,
      participants: [
        {
          id: authStore.user.id,
          username: authStore.user.username,
          avatar: authStore.user.avatar,
          karma: authStore.user.karma || 0,
          created_at: authStore.user.created_at || '2025-01-01T00:00:00Z'
        },
        customerServiceUser
      ],
      user: customerServiceUser,
      last_message: {
        id: 0,
        content: '您好！我是丰川祥子，有什么可以帮助您的吗？',
        sender: customerServiceUser,
        receiver: {
          id: authStore.user.id,
          username: authStore.user.username,
          avatar: authStore.user.avatar,
          karma: authStore.user.karma || 0,
          created_at: authStore.user.created_at || '2025-01-01T00:00:00Z'
        },
        conversationId: Date.now() + 1000000000000,
        is_read: false,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      },
      unread_count: 1,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString()
    }

    addConversation(customerServiceConversation)
    selectConversation(customerServiceConversation.id)

    // 保存到localStorage
    try {
      localStorage.setItem('customer_service_conversation', JSON.stringify(customerServiceConversation))
    } catch (error) {
      componentLogger.error('Failed to save customer service conversation', {
        userId: authStore.user ? String(authStore.user.id) : undefined,
        action: 'save_customer_service_conversation_failed'
      }, error)
    }
  }

  // 加载客服对话
  const loadCustomerServiceConversation = (
    conversations: Conversation[],
    getOtherParticipant: (conversation: Conversation) => UserType | undefined,
    addConversation: (conversation: Conversation) => void
  ) => {
    try {
      const storedConversation = localStorage.getItem('customer_service_conversation')
      if (storedConversation && authStore.user) {
        const conversation = JSON.parse(storedConversation)

        // 检查是否已存在
        const existingConv = conversations.find(conv => {
          const otherUser = getOtherParticipant(conv)
          return otherUser && isCustomerServiceName(otherUser.username)
        })

        if (existingConv) {
          // 修补已存在的客服会话：补全可能缺失的头像和最后消息
          const otherUser = getOtherParticipant(existingConv)
          if (otherUser && !otherUser.avatar) {
            otherUser.avatar = '/saki.jpg'
          }
          // 补全 last_message：服务器可能返回 null（last_message_content 为空时）
          if (!existingConv.last_message && conversation.last_message) {
            existingConv.last_message = conversation.last_message
          } else if (existingConv.last_message && !existingConv.last_message.created_at) {
            existingConv.last_message.created_at = existingConv.updated_at || existingConv.created_at || new Date().toISOString()
          }
        } else if (authStore.user) {
          // 使用缓存的 bot 用户或 conversation 中保存的用户信息
          const botUser = cachedBotUser.value || conversation.user || {
            id: -1,
            username: CUSTOMER_SERVICE_USERNAME,
            avatar: '/saki.jpg',
            karma: 0,
            created_at: '2025-01-01T00:00:00Z'
          }
          conversation.participants = [
            {
              id: authStore.user.id,
              username: authStore.user.username,
              avatar: authStore.user.avatar,
              karma: authStore.user.karma || 0,
              created_at: authStore.user.created_at || '2025-01-01T00:00:00Z'
            },
            botUser
          ]
          addConversation(conversation)
        }
      }
    } catch (error) {
      componentLogger.error('Failed to load customer service conversation', {
        userId: authStore.user ? String(authStore.user.id) : undefined,
        action: 'load_customer_service_conversation_failed'
      }, error)
    }
  }

  const handleNewMessage = () => {
    errorMessage.value = ''
    if (window.innerWidth < 768) {
      isInCreateMode.value = true
    } else {
      showNewMessageDialog.value = true
    }
  }

  const cancelCreateMode = () => {
    isInCreateMode.value = false
    newMessageRecipient.value = ''
    errorMessage.value = ''
  }

  return {
    showNewMessageDialog,
    isInCreateMode,
    newMessageRecipient,
    isCreatingConversation,
    errorMessage,
    createNewConversation,
    createCustomerServiceConversation,
    loadCustomerServiceConversation,
    handleNewMessage,
    cancelCreateMode
  }
}
