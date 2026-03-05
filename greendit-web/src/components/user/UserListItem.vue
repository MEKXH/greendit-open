<template>
  <div class="flex items-center justify-between py-3 px-4">
    <router-link :to="`/user/${user.username}`" class="flex items-center space-x-3 min-w-0 flex-1">
      <div
        class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
        <img v-if="user.avatar" :src="user.avatar" :alt="user.username" class="w-full h-full object-cover" />
        <UserIcon v-else class="w-5 h-5 text-primary" />
      </div>
      <div class="min-w-0">
        <p class="text-sm font-medium text-foreground truncate">u/{{ user.username }}</p>
        <p v-if="user.karma !== undefined" class="text-xs text-muted-foreground">{{ user.karma }} 声望</p>
      </div>
    </router-link>
    <Button v-if="showFollowButton && !isCurrentUser" @click.prevent="handleToggleFollow" :disabled="followLoading"
      size="sm" :variant="isFollowingUser ? 'secondary' : 'default'"
      :class="!isFollowingUser ? 'bg-primary hover:bg-primary/90 text-primary-foreground' : ''"
      :aria-label="`${isFollowingUser ? '取消关注' : '关注'} ${user.username}`">
      <span v-if="followLoading" class="mr-1 animate-spin rounded-full h-3 w-3 border-b-2"
        :class="isFollowingUser ? 'border-primary' : 'border-white'"></span>
      {{ isFollowingUser ? '已关注' : '关注' }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { User as UserIcon } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useAuthStore } from '@/stores/auth'
import { useFollowAction } from '@/composables/useUserFollow'
import type { UserDTO } from '@/types/api'

const props = withDefaults(defineProps<{
  user: UserDTO
  showFollowButton?: boolean
}>(), {
  showFollowButton: true
})

const authStore = useAuthStore()
const { isFollowing: isFollowingUser, isLoading: followLoading, checkStatus, toggleFollow } = useFollowAction()

const isCurrentUser = computed(() => authStore.user?.id === props.user.id)

const handleToggleFollow = async () => {
  await toggleFollow(props.user.username)
}

onMounted(async () => {
  if (props.showFollowButton && !isCurrentUser.value && authStore.isAuthenticated) {
    await checkStatus(props.user.username)
  }
})
</script>
