<template>
    <div :class="[
        'border-r border-border flex flex-col',
        'w-full md:w-80',
        selectedConversationId && 'hidden md:flex'
    ]">
        <!-- 头部 -->
        <div class="p-3 sm:p-4 border-b border-border">
            <!-- 普通模式 -->
            <div v-if="!isInCreateMode" class="flex items-center justify-between">
                <h1 class="text-lg sm:text-xl font-semibold text-card-foreground">消息</h1>
                <div class="flex space-x-2">
                    <Button variant="outline" size="sm" @click="$emit('customerService')" class="text-xs sm:text-sm">
                        <span class="hidden sm:inline">客服</span>
                        <span class="sm:hidden">客服</span>
                    </Button>
                    <Button variant="outline" size="sm" @click="$emit('newMessage')" class="text-xs sm:text-sm">
                        <Plus class="w-3 sm:w-4 h-3 sm:h-4 mr-1" />
                        <span class="hidden sm:inline">新消息</span>
                        <span class="sm:hidden">新建</span>
                    </Button>
                </div>
            </div>

            <!-- 新建模式 - 仅移动端 -->
            <div v-else class="md:hidden">
                <div class="flex items-center space-x-2">
                    <Button variant="ghost" size="sm" class="p-1.5 -ml-1" @click="$emit('cancelCreateMode')">
                        <X class="w-5 h-5" />
                    </Button>
                    <div class="flex-1 ml-2">
                        <Input v-model="newMessageRecipient" placeholder="输入用户名..." class="text-sm"
                            @keydown.enter="$emit('createNewConversation', newMessageRecipient)"
                            @keydown.esc="$emit('cancelCreateMode')" ref="mobileRecipientInput" />
                    </div>
                    <Button @click="$emit('createNewConversation', newMessageRecipient)"
                        :disabled="!newMessageRecipient || isCreatingConversation" size="sm"
                        class="text-xs shrink-0 bg-primary hover:bg-primary/90 text-primary-foreground ml-2">
                        <span v-if="isCreatingConversation" class="flex items-center">
                            <div class="animate-spin rounded-full h-3 w-3 border-b-2 border-white mr-1"></div>
                        </span>
                        <span v-else>开始</span>
                    </Button>
                </div>
            </div>
        </div>

        <!-- 搜索框 - 新建模式下在移动端隐藏 -->
        <div v-if="!isInCreateMode" class="p-3 sm:p-4 border-b border-border">
            <div class="relative">
                <Search class="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
                <Input v-model="searchQuery" placeholder="搜索对话..." class="pl-10 text-sm sm:text-base" />
            </div>
        </div>

        <!-- 新建模式下的提示 - 仅移动端 -->
        <div v-else class="md:hidden p-3 border-b border-border">
            <p class="text-xs text-muted-foreground text-center">输入用户名开始新的对话</p>
        </div>

        <!-- 对话列表 -->
        <div class="flex-1 overflow-y-auto">
            <!-- 新建模式 - 仅移动端 -->
            <div v-if="isInCreateMode" class="md:hidden p-4 text-center">
                <div class="bg-green-50 dark:bg-green-900/20 rounded-lg p-6">
                    <User class="mx-auto h-12 w-12 text-green-600 mb-3" />
                    <h3 class="text-sm font-medium text-card-foreground mb-2">创建新对话</h3>
                    <p class="text-xs text-muted-foreground">
                        输入你想要发送消息的用户名，然后点击"开始"按钮
                    </p>
                </div>
            </div>

            <!-- 普通模式 -->
            <div v-else>
                <div v-if="isLoadingConversations" class="flex justify-center py-8">
                    <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500"></div>
                </div>

                <div v-else-if="filteredConversations.length === 0" class="text-center py-12">
                    <MessageCircle class="mx-auto h-12 w-12 text-gray-400 mb-2" />
                    <p class="text-muted-foreground text-sm">还没有消息</p>
                </div>

                <div v-else class="space-y-1 p-1 sm:p-2">
                    <div v-for="conversation in filteredConversations" :key="conversation.id"
                        class="relative overflow-hidden">
                        <!-- 删除按钮容器 - 移动端显示 -->
                        <div class="absolute inset-y-0 right-0 w-20 flex items-center justify-center bg-red-500 opacity-0 z-0 cursor-pointer"
                            :ref="el => setConversationDeleteButtonRef(el, conversation.id)"
                            style="transform: translateX(100px);" @click.stop="handleDeleteClick(conversation.id)">
                            <div class="flex flex-col items-center justify-center w-full h-full text-white">
                                <Trash2 class="w-6 h-6 mb-1" />
                                <span class="text-xs font-medium">删除</span>
                            </div>
                        </div>

                        <div :class="[
                            'flex items-center p-3 sm:p-3 rounded-lg cursor-pointer transition-colors touch-manipulation relative group bg-card',
                            selectedConversationId === conversation.id
                                ? 'bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-700'
                                : 'hover:bg-accent active:bg-accent/80'
                        ]" @click="$emit('selectConversation', conversation.id)"
                            @touchstart="handleTouchStart($event, conversation.id)"
                            @touchmove="handleTouchMove($event, conversation.id)"
                            @touchend="handleTouchEnd($event, conversation.id)"
                            :ref="el => setConversationItemRef(el, conversation.id)"
                            style="transform: translateX(0); z-index: 2; position: relative;"
                            :data-swiping="activeConversationId === conversation.id && isSwiping">
                            <!-- 用户头像 -->
                            <div
                                class="w-10 h-10 sm:w-10 sm:h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
                                <img v-if="getOtherParticipant(conversation)?.avatar"
                                    :src="getOtherParticipant(conversation)!.avatar"
                                    :alt="getOtherParticipant(conversation)?.username || '用户'"
                                    class="w-full h-full object-cover" />
                                <User v-else class="w-4 sm:w-5 h-4 sm:h-5 text-green-600" />
                            </div>

                            <div class="ml-3 flex-1 min-w-0">
                                <!-- 用户名 -->
                                <div class="flex items-center justify-between">
                                    <p class="text-sm sm:text-sm font-medium text-card-foreground truncate">
                                        {{ getOtherParticipant(conversation)?.username || '未知用户' }}
                                    </p>
                                    <span class="text-xs text-muted-foreground shrink-0 ml-2">
                                        {{ conversation.last_message?.created_at ?
                                            formatRelativeTime(conversation.last_message.created_at) : '未知时间' }}
                                    </span>
                                </div>

                                <!-- 最后一条消息 -->
                                <div class="flex items-center justify-between mt-1">
                                    <p class="text-xs sm:text-sm text-muted-foreground truncate">
                                        {{ conversation.last_message?.content || '暂无消息' }}
                                    </p>
                                    <div class="flex items-center space-x-1 relative">
                                        <Badge v-if="conversation.unread_count > 0" variant="destructive"
                                            class="text-xs shrink-0 rounded-full h-5 min-w-5 flex items-center justify-center px-1.5">
                                            {{ conversation.unread_count }}
                                        </Badge>

                                        <!-- 删除按钮 - 桌面端显示 -->
                                        <Button variant="ghost" size="sm"
                                            class="hidden md:flex opacity-0 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity p-1 h-6 w-6 hover:bg-red-100 dark:hover:bg-red-900/30 rounded-full focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none"
                                            aria-label="删除对话"
                                            @click.stop="$emit('deleteConversation', conversation.id)">
                                            <Trash2 class="w-4 h-4 text-red-500" />
                                        </Button>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Search results from API -->
                <div v-if="searchQuery && searchResults.length > 0" class="border-t border-border mt-2 pt-2">
                    <p class="px-3 py-1 text-xs text-muted-foreground font-medium">消息搜索结果</p>
                    <div v-for="msg in searchResults" :key="msg.id"
                        class="flex items-center p-3 rounded-lg cursor-pointer hover:bg-accent"
                        @click="$emit('selectConversation', msg.sender_id === currentUser?.id ? msg.recipient_id : msg.sender_id)">
                        <div
                            class="w-8 h-8 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
                            <User class="w-4 h-4 text-green-600" />
                        </div>
                        <div class="ml-3 flex-1 min-w-0">
                            <p class="text-xs font-medium text-foreground truncate">
                                {{ msg.sender_id === currentUser?.id ? msg.recipient.username : msg.sender.username }}
                            </p>
                            <p class="text-xs text-muted-foreground truncate">{{ msg.content }}</p>
                        </div>
                    </div>
                </div>

                <div v-if="searchQuery && isSearching" class="flex justify-center py-4">
                    <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-green-500"></div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Plus, Search, MessageCircle, User, X, Trash2 } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import { formatRelativeTime } from '@/lib/utils'
import { useSwipeToDelete } from '@/composables/useSwipeToDelete'
import { searchMessages } from '@/api/message'
import type { Conversation, User as UserType } from '@/types/entities'
import type { MessageResponse } from '@/types/api'

interface Props {
    conversations: Conversation[]
    selectedConversationId: number | null
    isLoadingConversations: boolean
    isInCreateMode: boolean
    isCreatingConversation: boolean
    searchQuery: string
    newMessageRecipient: string
    currentUser: UserType | null
}

interface Emits {
    (e: 'selectConversation', conversationId: number): void
    (e: 'customerService'): void
    (e: 'newMessage'): void
    (e: 'cancelCreateMode'): void
    (e: 'createNewConversation', recipient: string): void
    (e: 'deleteConversation', conversationId: number): void
    (e: 'update:newMessageRecipient', value: string): void
    (e: 'update:searchQuery', value: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

// 滑动删除功能
const {
    isSwiping,
    activeItemId: activeConversationId,
    setDeleteButtonRef,
    setItemRef,
    handleTouchStart,
    handleTouchMove,
    handleTouchEnd,
    handleDeleteClick,
    resetAllSwipeStates
} = useSwipeToDelete({
    onDelete: (id) => emit('deleteConversation', id)
})

// API 搜索状态
const searchResults = ref<MessageResponse[]>([])
const isSearching = ref(false)
let searchTimer: ReturnType<typeof setTimeout> | null = null

// 防抖搜索
watch(() => props.searchQuery, (query) => {
    if (searchTimer) clearTimeout(searchTimer)
    if (!query || query.length < 2) {
        searchResults.value = []
        isSearching.value = false
        return
    }
    isSearching.value = true
    searchTimer = setTimeout(async () => {
        try {
            const response = await searchMessages(query, { page: 1, page_size: 20 })
            searchResults.value = response.data || []
        } catch {
            searchResults.value = []
        } finally {
            isSearching.value = false
        }
    }, 300)
})

// 计算属性
const filteredConversations = computed(() => {
    if (!props.searchQuery) return props.conversations

    return props.conversations.filter(conversation => {
        const otherUser = getOtherParticipant(conversation)
        return otherUser?.username.toLowerCase().includes(props.searchQuery.toLowerCase()) || false
    })
})

// v-model 计算属性用于输入框
const newMessageRecipient = computed({
    get: () => props.newMessageRecipient,
    set: (value: string) => emit('update:newMessageRecipient', value)
})

const searchQuery = computed({
    get: () => props.searchQuery,
    set: (value: string) => emit('update:searchQuery', value)
})

// 获取对话中的另一个参与者
const getOtherParticipant = (conversation: Conversation): UserType | undefined => {
    if (!props.currentUser || !conversation.participants || conversation.participants.length === 0) return undefined
    const otherParticipant = conversation.participants.find(p => p.id !== props.currentUser!.id)
    return otherParticipant || conversation.participants[0]
}

// 设置引用的适配器函数
const setConversationItemRef = setItemRef
const setConversationDeleteButtonRef = setDeleteButtonRef


// 暴露方法给父组件
defineExpose({
    resetSwipeStates: resetAllSwipeStates
})
</script>

<style scoped>
/* 移动端滑动优化 */
.touch-manipulation {
    touch-action: pan-y;
}

/* 滑动时的视觉反馈 */
[data-swiping="true"] {
    user-select: none;
    -webkit-user-select: none;
}

/* 改善滑动流畅性 */
.relative.overflow-hidden {
    will-change: transform;
}

/* 删除按钮样式优化 */
.absolute.inset-y-0.right-0 {
    will-change: transform, opacity;
}

/* 防止滑动时的文本选择 */
.group[data-swiping="true"] * {
    user-select: none;
    -webkit-user-select: none;
}
</style>