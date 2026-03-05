<template>
  <div class="max-w-6xl mx-auto h-[calc(100vh-8rem)]">
    <div class="bg-card rounded-lg shadow-sm border border-border h-full flex">
      <!-- 对话列表侧边栏 -->
      <MessageSidebar :conversations="conversations" :selected-conversation-id="selectedConversationId"
        :is-loading-conversations="isLoadingConversations" :is-in-create-mode="isInCreateMode"
        :is-creating-conversation="isCreatingConversation" :search-query="searchQuery"
        :new-message-recipient="newMessageRecipient" :current-user="authStore.user"
        @select-conversation="handleSelectConversation" @customer-service="handleCustomerService"
        @new-message="handleNewMessage" @cancel-create-mode="cancelCreateMode"
        @create-new-conversation="handleCreateNewConversation" @delete-conversation="handleDeleteConversation"
        @update:newMessageRecipient="newMessageRecipient = $event" @update:searchQuery="searchQuery = $event"
        ref="sidebarRef" />

      <!-- 消息区域 -->
      <MessageConversationArea :selected-conversation-id="selectedConversationId" :conversations="conversations"
        :current-user="authStore.user" @message-sent="handleMessageSent" @back-to-list="handleBackToList" />
    </div>

    <!-- 新消息对话框 -->
    <NewMessageDialog :is-open="showNewMessageDialog" :is-in-create-mode="isInCreateMode"
      :is-creating="isCreatingConversation" :error-message="errorMessage"
      @update:is-open="showNewMessageDialog = $event" @create="handleCreateNewConversation" />

    <!-- 删除确认对话框 -->
    <DeleteConversationDialog :is-open="showDeleteConfirmDialog" :user-to-delete="conversationToDeleteUser"
      @update:is-open="showDeleteConfirmDialog = $event" @confirm="confirmDeleteConversation" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch, onUnmounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useRoute } from 'vue-router'
import MessageSidebar from '@/components/message/MessageSidebar.vue'
import MessageConversationArea from '@/components/message/MessageConversationArea.vue'
import NewMessageDialog from '@/components/message/NewMessageDialog.vue'
import DeleteConversationDialog from '@/components/message/DeleteConversationDialog.vue'
import { useAuthStore } from '@/stores/auth'
import { useConversationStore } from '@/stores/conversation'
import { useNewConversation } from '@/composables/useNewConversation'
import { useMessageWebSocket } from '@/utils/websocket'
import type { Message } from '@/types/entities'

const route = useRoute()
const authStore = useAuthStore()
const sidebarRef = ref()
const messageWS = useMessageWebSocket()

// 搜索和删除状态
const searchQuery = ref('')
const showDeleteConfirmDialog = ref(false)
const conversationToDelete = ref<number | null>(null)

const conversationStore = useConversationStore()
const {
  conversations,
  isLoadingConversations,
  selectedConversationId
} = storeToRefs(conversationStore)
const {
  getOtherParticipant,
  loadConversations,
  selectConversation,
  handleMessageSent,
  deleteConversation
} = conversationStore

const {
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
} = useNewConversation()

// 计算属性
const conversationToDeleteUser = computed(() => {
  if (!conversationToDelete.value) return null
  const conversation = conversations.value.find(c => c.id === conversationToDelete.value)
  return conversation && conversation.participants && conversation.participants.length > 0 ? getOtherParticipant(conversation) : null
}) as any

// 事件处理方法
const handleSelectConversation = (conversationId: number) => {
  selectConversation(conversationId)
  sidebarRef.value?.resetSwipeStates()
}

const handleCustomerService = () => {
  createCustomerServiceConversation(
    conversations.value,
    getOtherParticipant,
    selectConversation,
    (conversation) => conversations.value.unshift(conversation)
  )
}

const handleCreateNewConversation = (recipient: string) => {
  newMessageRecipient.value = recipient
  createNewConversation(
    recipient,
    conversations.value,
    getOtherParticipant,
    selectConversation,
    (conversation) => conversations.value.unshift(conversation)
  )
}

const handleDeleteConversation = (conversationId: number) => {
  showDeleteConfirm(conversationId)
}

// 监听路由查询参数
watch(() => route.query.to, (toUser) => {
  if (toUser && typeof toUser === 'string') {
    // 如果有to参数，自动进入新建模式并预填收件人
    newMessageRecipient.value = toUser
    if (window.innerWidth < 768) {
      // 移动端使用内联模式
      isInCreateMode.value = true
    } else {
      // 桌面端仍使用弹窗
      showNewMessageDialog.value = true
    }
  }
}, { immediate: true })

// 生命周期
onMounted(async () => {
  // 等待认证状态初始化完成（main.ts 中已经调用了 initializeAuth）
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

  // 初始化WebSocket连接
  if (authStore.isAuthenticated) {
    try {
      await messageWS.connect()
      // 注意：不要在这里订阅消息，useConversations 已经处理了 MessageType.CHAT 的订阅
      // 避免重复订阅导致重复请求
    } catch (error) {
      console.error('Failed to connect WebSocket:', error)
    }
  }

  await loadConversations()
  loadCustomerServiceConversation(
    conversations.value,
    getOtherParticipant,
    (conversation) => conversations.value.unshift(conversation)
  )
  // 重置滑动状态确保删除按钮初始隐藏
  setTimeout(() => {
    sidebarRef.value?.resetSwipeStates()
  }, 100)
})

// 清理WebSocket连接
onUnmounted(() => {
  messageWS.disconnect()
})


const handleBackToList = () => {
  selectedConversationId.value = null
}

// 显示删除确认对话框
const showDeleteConfirm = (conversationId: number) => {
  conversationToDelete.value = conversationId
  showDeleteConfirmDialog.value = true
}

// 确认删除对话
const confirmDeleteConversation = () => {
  if (conversationToDelete.value) {
    deleteConversation(conversationToDelete.value)
    conversationToDelete.value = null
    showDeleteConfirmDialog.value = false
    sidebarRef.value?.resetSwipeStates()
  }
}
</script>