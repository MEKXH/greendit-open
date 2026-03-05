<template>
  <div class="flex flex-col h-full">
    <!-- 对话头部 -->
    <div class="p-3 sm:p-4 border-b border-border bg-card">
      <div class="flex items-center">
        <!-- 移动端返回按钮 -->
        <Button variant="ghost" size="sm" class="md:hidden p-1.5 mr-2 -ml-1" @click="$emit('back')">
          <ArrowLeft class="w-5 h-5" />
        </Button>

        <div
          class="w-8 h-8 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
          <img v-if="otherUser.avatar" :src="otherUser.avatar" :alt="otherUser.username"
            class="w-full h-full object-cover" />
          <User v-else class="w-4 h-4 text-primary" />
        </div>
        <div class="ml-3">
          <h2 class="text-base sm:text-lg font-semibold text-card-foreground">{{ otherUser.username
            }}</h2>
          <p class="text-xs sm:text-sm text-muted-foreground">在线</p>
        </div>
      </div>
    </div>

    <!-- 消息列表 -->
    <div class="flex-1 overflow-y-auto p-3 sm:p-4 space-y-3 sm:space-y-4" ref="messagesContainer">
      <!-- 加载更多按钮 -->
      <div v-if="hasMore" class="text-center">
        <Button variant="ghost" size="sm" @click="loadMoreMessages" :disabled="isLoadingMore">
          <span v-if="isLoadingMore" class="flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-gray-500 mr-2"></div>
            加载中...
          </span>
          <span v-else>加载更早的消息</span>
        </Button>
      </div>

      <!-- 消息 -->
      <div v-for="message in messages" :key="message.id" class="flex group" :class="[
        message.sender.id === currentUserId ? 'justify-end' : 'justify-start'
      ]">
        <!-- 已撤回消息 -->
        <div v-if="message.is_revoked" class="px-3 py-1.5">
          <p class="text-xs text-muted-foreground italic">
            {{ message.sender.id === currentUserId ? '你撤回了一条消息' : '对方撤回了一条消息' }}
          </p>
        </div>
        <!-- 正常消息 -->
        <div v-else class="relative flex items-center" :class="[
          message.sender.id === currentUserId ? 'flex-row-reverse' : ''
        ]">
          <div :class="[
            'max-w-70 sm:max-w-xs lg:max-w-md px-3 sm:px-4 py-2 rounded-2xl',
            message.sender.id === currentUserId
              ? 'bg-green-500 text-white rounded-br-md'
              : 'bg-muted text-card-foreground rounded-bl-md'
          ]">
            <p class="text-sm">{{ message.content }}</p>
            <div :class="[
              'text-xs mt-1 flex items-center',
              message.sender.id === currentUserId ? 'text-green-100 justify-end' : 'text-muted-foreground'
            ]">
              <span>{{ formatTime(message.created_at) }}</span>
              <Check v-if="message.sender.id === currentUserId && message.is_read" class="w-3 h-3 ml-1" />
            </div>
          </div>
          <!-- 撤回按钮 - 自己发送的消息且在2分钟内 -->
          <button v-if="message.sender.id === currentUserId && canRevoke(message)" @click="handleRevoke(message)"
            aria-label="撤回消息"
            class="mx-2 text-xs text-muted-foreground hover:text-destructive px-2 py-1 rounded shrink-0 transition-opacity opacity-100 sm:opacity-0 sm:group-hover:opacity-100 sm:focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none">
            撤回
          </button>
        </div>
      </div>

      <!-- 加载消息提示 -->
      <div v-if="isLoadingMessages" class="text-center py-4">
        <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500 mx-auto"></div>
      </div>

      <!-- 空状态 -->
      <div v-if="!isLoadingMessages && messages.length === 0" class="text-center py-8">
        <MessageCircle class="mx-auto h-12 w-12 text-gray-400 mb-2" />
        <p class="text-muted-foreground">还没有消息，开始聊天吧！</p>
      </div>
    </div>

    <!-- 消息输入框 -->
    <div class="p-3 sm:p-4 border-t border-border bg-card">
      <!-- 错误提示 -->
      <Alert v-if="errorMessage" variant="destructive" class="mb-3">
        <AlertDescription>{{ errorMessage }}</AlertDescription>
      </Alert>

      <div class="flex items-end space-x-2">
        <div class="flex-1">
          <Textarea v-model="newMessage" placeholder="输入消息..." rows="1"
            class="resize-none min-h-10 max-h-24 sm:max-h-32 text-sm sm:text-base"
            @keydown="(e: KeyboardEvent) => handleKeyDown(e, handleSendMessage)"
            @input="() => { if (messageInput) adjustTextareaHeight() }" ref="messageInput" />
        </div>
        <Button @click="handleSendMessage" :disabled="!newMessage.trim() || isSendingMessage" size="sm"
          class="shrink-0 h-10 w-10 p-2 bg-primary hover:bg-primary/90 text-primary-foreground">
          <span v-if="isSendingMessage" class="flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
          </span>
          <Send v-else class="w-4 h-4" />
        </Button>
      </div>

      <!-- 输入提示 -->
      <div class="flex items-center justify-between mt-2 text-xs text-muted-foreground">
        <span class="hidden sm:inline">按 Enter 发送，Shift+Enter 换行</span>
        <span class="sm:hidden">点击按钮发送</span>
        <span v-if="newMessage.length > 0">{{ newMessage.length }}/1000</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch, computed } from 'vue'
import { User, MessageCircle, Send, Check, ArrowLeft } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useAuthStore } from '@/stores/auth'
import { useMessages } from '@/composables/useMessages'
import { useMessageInput } from '@/composables/useMessageInput'
import { useTimeFormat } from '@/composables/useTimeFormat'
import { useMessageWebSocket, MessageType } from '@/utils/websocket'
import { revokeMessage } from '@/api/message'
import { toast } from 'vue-sonner'
import type { Message, User as UserType } from '@/types/entities'

// Props
const props = defineProps<{
  conversationId: number
  otherUser: UserType
}>()

// Emits
const emit = defineEmits<{
  messageSent: [message: Message]
  back: []
}>()

const authStore = useAuthStore()
const messagesContainer = ref<HTMLElement>()
const messageWS = useMessageWebSocket()

// 使用组合式函数
const {
  messages,
  isLoadingMessages,
  isLoadingMore,
  isSendingMessage,
  hasMore,
  errorMessage,
  loadMessages,
  loadMoreMessages,
  sendMessage
} = useMessages(props.conversationId, props.otherUser)

const {
  newMessage,
  messageInput,
  handleKeyDown,
  adjustTextareaHeight,
  resetInput,
  focusInput
} = useMessageInput()

const { formatTime } = useTimeFormat()

// 计算属性
const currentUserId = computed(() => authStore.user?.id)

// 存储 WebSocket 取消订阅函数
let unsubscribeWS: (() => void) | null = null
let unsubscribeRevoke: (() => void) | null = null

// 发送已读回执函数
const sendReadReceipt = () => {
  if (props.otherUser?.id && currentUserId.value) {
    // 找出当前会话中来自对方的未读消息
    const unreadMessagesFromOther = messages.value.filter(msg =>
      msg.sender.id === props.otherUser.id && !msg.is_read
    )

    // 为每条未读消息发送已读回执
    unreadMessagesFromOther.forEach(msg => {
      messageWS.sendReadReceipt(msg.id, props.otherUser.id)
      // 标记消息为已读
      msg.is_read = true
    })
  }
}

// 判断消息是否可撤回（2分钟内）
const canRevoke = (message: Message) => {
  const twoMinutes = 2 * 60 * 1000
  const messageTime = new Date(message.created_at).getTime()
  return Date.now() - messageTime < twoMinutes
}

// 撤回消息（乐观更新 + 失败回滚）
const handleRevoke = async (message: Message) => {
  const originalContent = message.content
  const originalRevoked = message.is_revoked

  // 乐观更新
  message.is_revoked = true
  message.content = '消息已撤回'

  try {
    await revokeMessage(message.id)
    toast.success('消息已撤回')
  } catch (error: any) {
    // 回滚
    message.is_revoked = originalRevoked
    message.content = originalContent
    toast.error(error.response?.data?.message || '撤回失败，可能已超过2分钟')
  }
}

// 监听对话变化
watch(() => props.conversationId, async (newConversationId, oldConversationId) => {
  // 如果会话ID发生变化，立即清空消息列表，防止显示上一个会话的消息
  if (newConversationId !== oldConversationId) {
    messages.value = []
    errorMessage.value = ''
    isLoadingMessages.value = true
  }

  await loadMessages()
  await nextTick()
  scrollToBottom()

  // 消息加载完成后，发送已读回执
  if (newConversationId !== oldConversationId) {
    setTimeout(() => {
      sendReadReceipt()
    }, 500) // 延迟500ms发送，确保消息完全加载
  }
}, { immediate: true })

// 生命周期
onMounted(async () => {
  // 等待DOM完全渲染后再聚焦输入框
  await nextTick()
  await nextTick()
  focusInput()


  // 监听WebSocket实时消息
  unsubscribeWS = messageWS.onMessage((wsMessage) => {
    // 过滤掉非聊天消息（如发送确认消息）
    if (wsMessage.data?.message_type === 'delivery_confirmation') {
      return
    }

    // 扩展匹配条件：检查消息是否与当前会话的任一用户相关
    const isFromMe = wsMessage.from === currentUserId.value
    const isRelatedToCurrentConversation =
      (wsMessage.from === currentUserId.value && wsMessage.to === props.otherUser.id) ||  // 我发给对方
      (wsMessage.from === props.otherUser.id && wsMessage.to === currentUserId.value) ||  // 对方发给我
      (wsMessage.data?.sender_id === props.otherUser.id && wsMessage.data?.recipient_id === currentUserId.value) || // 使用data字段
      (wsMessage.data?.sender_id === currentUserId.value && wsMessage.data?.recipient_id === props.otherUser.id)    // 使用data字段

    if (isRelatedToCurrentConversation) {
      // 确定发送者和接收者
      const actualSender = isFromMe ? authStore.user! : props.otherUser
      const actualReceiver = isFromMe ? props.otherUser : authStore.user!

      // 安全地获取时间戳
      const getMessageTime = () => {
        try {
          // 尝试使用 WebSocket 消息的时间戳
          if (wsMessage.timestamp) {
            const timestamp = typeof wsMessage.timestamp === 'string'
              ? parseInt(wsMessage.timestamp, 10)
              : wsMessage.timestamp

            if (!isNaN(timestamp) && timestamp > 0) {
              // 13位毫秒级时间戳
              return new Date(timestamp).toISOString()
            }
          }

          // 如果 WebSocket 时间戳无效，尝试使用 data 字段中的时间
          if (wsMessage.data?.created_at || wsMessage.data?.timestamp) {
            const dataTime = wsMessage.data.created_at || wsMessage.data.timestamp

            if (typeof dataTime === 'number') {
              return new Date(dataTime).toISOString()
            } else {
              return new Date(dataTime).toISOString()
            }
          }

          // 最后使用当前时间作为备选
          return new Date().toISOString()
        } catch (error) {
          console.warn('时间解析失败，使用当前时间:', error)
          return new Date().toISOString()
        }
      }

      // 创建新的消息对象
      const newMessage: Message = {
        id: wsMessage.message_id || wsMessage.data?.message_id || Date.now(),
        content: wsMessage.content || wsMessage.data?.content || '',
        sender: actualSender,
        receiver: actualReceiver,
        conversationId: props.conversationId,
        is_read: false,
        created_at: getMessageTime(),
        updated_at: getMessageTime()
      }

      // 检查是否是自己发送的消息的回显（乐观更新已添加），若是则更新 ID 即可
      if (isFromMe) {
        const optimisticMsg = messages.value.find(msg =>
          msg.sender.id === currentUserId.value &&
          msg.content === newMessage.content &&
          Math.abs(new Date(msg.created_at).getTime() - new Date(newMessage.created_at).getTime()) < 10000
        )
        if (optimisticMsg) {
          // 用服务器 ID 替换本地临时 ID，便于后续撤回等操作
          if (wsMessage.message_id) {
            optimisticMsg.id = wsMessage.message_id
          }
          return
        }
      }

      // 检查消息是否已存在，避免重复添加
      const messageExists = messages.value.some(msg => {
        if (wsMessage.message_id && msg.id === wsMessage.message_id) return true
        const timeDiff = Math.abs(new Date(msg.created_at).getTime() - new Date(newMessage.created_at).getTime())
        return msg.content === newMessage.content && msg.sender.id === newMessage.sender.id && timeDiff < 10000
      })

      if (!messageExists) {
        messages.value.push(newMessage)

        // 按时间排序，确保消息顺序正确（防止 WebSocket 乱序到达）
        messages.value.sort((a, b) =>
          new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
        )

        nextTick(() => {
          scrollToBottom()
        })
      }
    }
  })

  // 监听撤回事件
  unsubscribeRevoke = messageWS.subscribe(MessageType.REVOKE, (wsMessage) => {
    const revokedMessageId = wsMessage.message_id || wsMessage.data?.message_id
    if (revokedMessageId) {
      const msg = messages.value.find(m => m.id === revokedMessageId)
      if (msg) {
        msg.is_revoked = true
        msg.content = '消息已撤回'
      }
    }
  })

  // 初始加载完成后发送已读回执
  setTimeout(() => {
    sendReadReceipt()
  }, 1000) // 延迟1秒发送，确保初始消息完全加载
})

// 在组件卸载时取消订阅 - 必须在 setup 顶层调用
onUnmounted(() => {
  if (unsubscribeWS) {
    unsubscribeWS()
  }
  if (unsubscribeRevoke) {
    unsubscribeRevoke()
  }
})

// 发送消息处理
const handleSendMessage = async () => {
  const content = newMessage.value.trim()
  if (!content) return

  await sendMessage(content, (message) => {
    emit('messageSent', message)
    scrollToBottom()
  })

  await resetInput()
  await nextTick()
  scrollToBottom()
}

const scrollToBottom = () => {
  if (messagesContainer.value) {
    messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
  }
}


</script>