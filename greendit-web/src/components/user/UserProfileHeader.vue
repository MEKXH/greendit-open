<template>
    <div class="bg-card rounded-lg shadow-sm border border-border p-4 sm:p-6">
        <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between space-y-4 sm:space-y-0">
            <div class="flex items-center space-x-3 sm:space-x-4 min-w-0 flex-1">
                <div
                    class="w-16 h-16 sm:w-20 sm:h-20 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
                    <img v-if="userProfile.avatar" :src="userProfile.avatar" :alt="userProfile.username"
                        class="w-full h-full object-cover rounded-full" />
                    <User v-else class="w-8 h-8 sm:w-10 sm:h-10 text-primary" />
                </div>
                <div class="min-w-0 flex-1">
                    <h1 class="text-xl sm:text-2xl md:text-3xl font-bold text-foreground truncate">
                        u/{{ userProfile.username }}
                    </h1>
                    <div
                        class="flex flex-wrap items-center gap-x-3 sm:gap-x-4 mt-2 text-xs sm:text-sm text-muted-foreground">
                        <span>{{ userStats.postCount }} 帖子</span>
                        <span>{{ userStats.commentCount }} 评论</span>
                        <span>{{ userStats.karma }} 声望</span>
                        <span v-if="followStats">{{ followStats.followers_count }} 关注者</span>
                        <span v-if="followStats">{{ followStats.following_count }} 正在关注</span>
                    </div>
                </div>
            </div>

            <div v-if="!isOwnProfile" class="flex items-center space-x-2 sm:space-x-3 shrink-0">
                <Button @click="handleToggleFollow" :disabled="followLoading" size="sm"
                    :variant="isFollowingUser ? 'secondary' : 'default'"
                    :class="!isFollowingUser ? 'bg-primary hover:bg-primary/90 text-primary-foreground whitespace-nowrap' : 'whitespace-nowrap'">
                    {{ isFollowingUser ? '已关注' : '关注' }}
                </Button>
                <Button variant="outline" size="sm" class="whitespace-nowrap" @click="$emit('sendMessage')">
                    发消息
                </Button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { User } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import { useFollowAction } from '@/composables/useUserFollow'
import type { User as UserType } from '@/types/entities'

interface Props {
    userProfile: UserType
    userStats: {
        postCount: number
        commentCount: number
        karma: number
    }
    followStats?: {
        followers_count: number
        following_count: number
    }
    isOwnProfile: boolean
}

const props = defineProps<Props>()

defineEmits<{
    sendMessage: []
}>()

const authStore = useAuthStore()
const { isFollowing: isFollowingUser, isLoading: followLoading, checkStatus, toggleFollow } = useFollowAction()

const handleToggleFollow = async () => {
    await toggleFollow(props.userProfile.username)
}

onMounted(async () => {
    if (!props.isOwnProfile && authStore.isAuthenticated) {
        await checkStatus(props.userProfile.username)
    }
})
</script>