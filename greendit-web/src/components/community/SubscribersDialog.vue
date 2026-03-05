<template>
  <Dialog :open="isOpen" @update:open="$emit('update:isOpen', $event)">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>社区成员</DialogTitle>
        <DialogDescription>{{ communityName }} 的订阅者列表</DialogDescription>
      </DialogHeader>
      <div class="max-h-96 overflow-y-auto">
        <div v-if="isLoading" class="flex justify-center py-8">
          <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500"></div>
        </div>
        <div v-else-if="subscribers.length === 0" class="text-center py-8">
          <p class="text-muted-foreground text-sm">暂无订阅者</p>
        </div>
        <div v-else class="divide-y divide-border">
          <div v-for="user in subscribers" :key="user.id" class="flex items-center justify-between py-3 px-2">
            <router-link :to="`/user/${user.username}`" class="flex items-center space-x-3 min-w-0 flex-1"
              @click="$emit('update:isOpen', false)">
              <div
                class="w-8 h-8 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
                <img v-if="user.avatar" :src="user.avatar" :alt="user.username" class="w-full h-full object-cover" />
                <User v-else class="w-4 h-4 text-green-600" />
              </div>
              <span class="text-sm font-medium text-foreground truncate">u/{{ user.username }}</span>
            </router-link>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { User } from 'lucide-vue-next'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog'
import { getSubscribers } from '@/api/community'
import type { UserDTO } from '@/types/api'

const props = defineProps<{
  isOpen: boolean
  communityName: string
}>()

defineEmits<{
  'update:isOpen': [value: boolean]
}>()

const subscribers = ref<UserDTO[]>([])
const isLoading = ref(false)

watch(() => props.isOpen, async (open) => {
  if (open && subscribers.value.length === 0) {
    isLoading.value = true
    try {
      const response = await getSubscribers(props.communityName, { page: 1, page_size: 50 })
      subscribers.value = (response.data || []) as UserDTO[]
    } catch {
      subscribers.value = []
    } finally {
      isLoading.value = false
    }
  }
})
</script>
