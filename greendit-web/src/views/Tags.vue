<template>
  <div class="max-w-4xl mx-auto space-y-4">
    <div class="bg-card rounded-lg shadow-sm border p-4">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center">
          <TagIcon class="w-5 h-5 text-primary" />
        </div>
        <div>
          <h1 class="text-lg sm:text-xl font-bold text-foreground">热门标签</h1>
          <p class="text-xs text-muted-foreground">浏览社区中的热门话题标签</p>
        </div>
      </div>
    </div>

    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="tags.length === 0" class="bg-card rounded-lg shadow-sm border p-8 text-center">
      <TagIcon class="mx-auto h-12 w-12 text-muted-foreground mb-2" />
      <p class="text-muted-foreground">暂无标签</p>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      <router-link v-for="tag in tags" :key="tag.id" :to="`/tags/${tag.id}`"
        class="bg-card rounded-lg shadow-sm border p-4 hover:border-green-300 dark:hover:border-green-700 transition-colors">
        <div class="flex items-center gap-2 mb-2">
          <div class="w-3 h-3 rounded-full" :style="{ backgroundColor: tag.color || '#22c55e' }"></div>
          <span class="font-medium text-foreground">{{ tag.name }}</span>
        </div>
        <p v-if="tag.description" class="text-xs text-muted-foreground line-clamp-2 mb-2">{{ tag.description }}</p>
        <p class="text-xs text-muted-foreground">{{ tag.usage_count }} 次使用</p>
      </router-link>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Tag as TagIcon } from 'lucide-vue-next'
import { getPopularTags } from '@/api/tag'
import type { Tag } from '@/types/api'

const tags = ref<Tag[]>([])
const isLoading = ref(true)

onMounted(async () => {
  try {
    const response = await getPopularTags({ limit: 50 })
    tags.value = response.data || []
  } catch {
    tags.value = []
  } finally {
    isLoading.value = false
  }
})
</script>
