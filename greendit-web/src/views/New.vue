<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <div>
        <h1 class="text-xl sm:text-2xl font-bold text-foreground">最新帖子</h1>
        <p class="text-muted-foreground mt-1 text-sm sm:text-base">刚刚发布的内容</p>
      </div>
      <Button
        class="bg-primary hover:bg-primary/90 text-primary-foreground h-9 w-9 p-0 shadow-sm hover:shadow-md transition-all duration-200 hover:-translate-y-0.5"
        as-child>
        <router-link to="/create-post" class="flex items-center justify-center">
          <Plus class="w-4 h-4" />
        </router-link>
      </Button>
    </div>

    <div v-if="isLoading && posts.length === 0" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="posts.length === 0" class="text-center py-12">
      <div class="text-muted-foreground mb-6">
        <Clock class="mx-auto h-12 w-12 mb-4 opacity-50" />
        <h3 class="text-lg font-medium mb-2">没有新帖子</h3>
        <p class="text-sm">还没有新的内容发布</p>
      </div>
    </div>

    <div v-else class="space-y-3">
      <PostCard v-for="post in posts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
        @save="handleSave" />

      <!-- Infinite Scroll Sentinel -->
      <div ref="infiniteScrollTarget" class="py-8 flex justify-center min-h-12">
        <Loader2 v-if="isLoadingMore && hasMore" class="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { Clock, Plus } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import { usePostStore } from '@/stores/post'
import { Button } from '@/components/ui/button'
import { useInfiniteScroll } from '@/composables/useInfiniteScroll'

const postStore = usePostStore()
const isLoading = computed(() => postStore.getLoadingForView('new'))
const isLoadingMore = ref(false)

const posts = computed(() => postStore.getPostsForView('new'))
const hasMore = computed(() => postStore.getHasMoreForView('new'))

onMounted(async () => {
  if (posts.value.length === 0) {
    await loadPosts()
  }
})

const loadMore = async (): Promise<boolean> => {
  if (isLoadingMore.value || !hasMore.value) return false

  try {
    const previousCount = posts.value.length
    isLoadingMore.value = true
    await postStore.fetchMorePosts({ sort: 'new' })
    return posts.value.length > previousCount
  } catch (error) {
    console.error('Failed to load more posts:', error)
    return false
  } finally {
    isLoadingMore.value = false
  }
}

// @ts-ignore
const { target: infiniteScrollTarget } = useInfiniteScroll(loadMore)

const loadPosts = async () => {
  try {
    await postStore.fetchPosts({ sort: 'new' })
  } catch (error) {
    console.error('Failed to load new posts:', error)
  }
}


const handleUpvote = async (postId: number) => {
  await postStore.upvotePost(postId)
}

const handleDownvote = async (postId: number) => {
  await postStore.downvotePost(postId)
}

const handleSave = async (postId: number) => {
  await postStore.togglePostSave(postId)
}
</script>
