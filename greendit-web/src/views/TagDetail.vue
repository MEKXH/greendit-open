<template>
  <div class="max-w-4xl mx-auto space-y-4">
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <template v-else-if="tag">
      <div class="bg-card rounded-lg shadow-sm border p-4">
        <div class="flex items-center gap-3">
          <Button variant="ghost" size="sm" @click="router.back()">
            <ArrowLeft class="w-4 h-4" />
          </Button>
          <div class="w-4 h-4 rounded-full shrink-0" :style="{ backgroundColor: tag.color || '#22c55e' }"></div>
          <div>
            <h1 class="text-lg font-bold text-foreground">{{ tag.name }}</h1>
            <p v-if="tag.description" class="text-xs text-muted-foreground">{{ tag.description }}</p>
          </div>
          <span class="ml-auto text-xs text-muted-foreground">{{ tag.usage_count }} 次使用</span>
        </div>
      </div>

      <div v-if="posts.length === 0" class="bg-card rounded-lg shadow-sm border p-8 text-center">
        <p class="text-muted-foreground">该标签下暂无帖子</p>
      </div>

      <div v-else class="space-y-3">
        <PostCard v-for="post in posts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
          @save="handleSave" />
      </div>
    </template>

    <div v-else class="text-center py-12">
      <AlertTriangle class="mx-auto h-12 w-12 text-gray-400 mb-4" />
      <h2 class="text-xl font-semibold text-foreground mb-2">标签不存在</h2>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, AlertTriangle } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import PostCard from '@/components/PostCard.vue'
import { getTagById } from '@/api/tag'
import { usePostStore } from '@/stores/post'
import type { Tag } from '@/types/api'
import type { Post } from '@/types/entities'

const route = useRoute()
const router = useRouter()
const postStore = usePostStore()

const tagId = Number(route.params.id)
const tag = ref<Tag | null>(null)
const posts = ref<Post[]>([])
const isLoading = ref(true)

onMounted(async () => {
  try {
    tag.value = await getTagById(tagId)
    await postStore.fetchPosts({ tag: tag.value.name })
    posts.value = postStore.getPostsForView('new')
  } catch {
    tag.value = null
  } finally {
    isLoading.value = false
  }
})

const handleUpvote = async (postId: number) => {
  try { await postStore.upvotePost(postId) } catch { /* */ }
}
const handleDownvote = async (postId: number) => {
  try { await postStore.downvotePost(postId) } catch { /* */ }
}
const handleSave = async (postId: number) => {
  try { await postStore.togglePostSave(postId) } catch { /* */ }
}
</script>
