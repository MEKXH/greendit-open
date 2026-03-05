<template>
    <div :class="[
        'flex flex-col',
        'w-full md:flex-1',
        !selectedConversationId && 'hidden md:flex'
    ]">
        <!-- 选择提示或消息内容 -->
        <div v-if="!selectedConversationId" class="flex-1 flex items-center justify-center text-muted-foreground">
            <div class="text-center">
                <MessageCircle class="mx-auto h-16 w-16 text-gray-300 dark:text-muted-foreground mb-4" />
                <p class="text-lg font-medium">选择一个对话开始聊天</p>
                <p class="text-sm text-gray-400 dark:text-muted-foreground/80 mt-1">或点击"新消息"开始新的对话</p>
            </div>
        </div>

        <!-- 消息对话区域 -->
        <MessageConversation v-else-if="selectedConversation && getOtherParticipant(selectedConversation)"
            :key="selectedConversationId" :conversation-id="selectedConversationId"
            :other-user="getOtherParticipant(selectedConversation)!" @message-sent="$emit('messageSent', $event)"
            @back="$emit('backToList')" />
    </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { MessageCircle } from 'lucide-vue-next'
import MessageConversation from '@/components/message/MessageConversation.vue'
import type { Conversation, Message, User as UserType } from '@/types/entities'

interface Props {
    selectedConversationId: number | null
    conversations: Conversation[]
    currentUser: UserType | null
}

interface Emits {
    (e: 'messageSent', message: Message): void
    (e: 'backToList'): void
}

const props = defineProps<Props>()
defineEmits<Emits>()

// 计算属性
const selectedConversation = computed(() => {
    return props.conversations.find(c => c.id === props.selectedConversationId)
})

// 获取对话中的另一个参与者
const getOtherParticipant = (conversation: Conversation): UserType | undefined => {
    if (!props.currentUser || !conversation.participants || conversation.participants.length === 0) return undefined
    const otherParticipant = conversation.participants.find(p => p.id !== props.currentUser!.id)
    return otherParticipant || conversation.participants[0]
}
</script>