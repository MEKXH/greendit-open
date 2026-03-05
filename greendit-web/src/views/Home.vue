<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <div>
        <h1 class="text-xl sm:text-2xl font-bold text-foreground">欢迎来到 Greendit</h1>
        <p class="text-muted-foreground mt-1 text-sm sm:text-base">发现有趣的内容和社区</p>
      </div>
      <div class="flex items-center space-x-2">
        <Button
          class="bg-primary hover:bg-primary/90 text-primary-foreground h-9 w-9 p-0 shadow-sm hover:shadow-md transition-all duration-200 hover:-translate-y-0.5"
          as-child aria-label="创建新帖子">
          <router-link to="/create-post" class="flex items-center justify-center">
            <Plus class="w-4 h-4" />
          </router-link>
        </Button>
        <Select v-model="sortBy">
          <SelectTrigger class="w-[100px] border-border" aria-label="帖子排序">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectLabel>排序</SelectLabel>
              <SelectItem value="hot">热门</SelectItem>
              <SelectItem value="new">最新</SelectItem>
              <SelectItem value="rising">上升</SelectItem>
              <SelectItem value="top">最佳</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>
    </div>

    <div v-if="isLoading && posts.length === 0" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="posts.length === 0" class="text-center py-12">
      <div class="text-muted-foreground mb-6">
        <MessageCircle class="mx-auto h-12 w-12 mb-4 opacity-50" aria-hidden="true" />
        <h3 class="text-lg font-medium mb-2">还没有帖子</h3>
        <p class="text-sm">来发布第一篇帖子吧！</p>
      </div>
    </div>

    <div v-else class="space-y-3">
      <PostCard v-for="post in posts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
        @save="handleSave" />

      <!-- Infinite Scroll Sentinel -->
      <div ref="infiniteScrollTarget" class="py-8 flex justify-center min-h-12">
        <Loader2 v-if="isLoadingMore" class="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { MessageCircle, Plus } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import { Button } from '@/components/ui/button'
import { usePostStore } from '@/stores/post'
import { toast } from 'vue-sonner'
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectTrigger, SelectValue, } from '@/components/ui/select'
import { useInfiniteScroll } from '@/composables/useInfiniteScroll'

const postStore = usePostStore()
const sortBy = ref<'hot' | 'new' | 'rising' | 'top'>('hot')
const isLoading = computed(() => postStore.getLoadingForView(sortBy.value))
const isLoadingMore = ref(false)

const posts = computed(() => postStore.getPostsForView(sortBy.value))
const hasMore = computed(() => postStore.getHasMoreForView(sortBy.value))

onMounted(async () => {
  if (posts.value.length === 0) {
    await loadPosts()
  }
})

// 监听 sortBy 变化，自动重新加载帖子
watch(sortBy, () => {
  loadPosts()
})

const loadPosts = async () => {
  try {
    await postStore.fetchPosts({ sort: sortBy.value })
  } catch (error: any) {
    console.error('Failed to load posts:', error)
    toast.error(error.response?.data?.message || error.message || '无法加载帖子列表')
  }
}

const loadMore = async (): Promise<boolean> => {
  // Prevent duplicate requests and verify we have more posts
  if (isLoadingMore.value || !hasMore.value) return false

  try {
    const previousCount = posts.value.length
    isLoadingMore.value = true
    await postStore.fetchMorePosts({ sort: sortBy.value })
    return posts.value.length > previousCount
  } catch (error: any) {
    console.error('Failed to load more posts:', error)
    toast.error(error.response?.data?.message || error.message || '无法加载更多帖子')
    return false
  } finally {
    isLoadingMore.value = false
  }
}

const infiniteScroll = useInfiniteScroll(loadMore)
// @ts-ignore
const infiniteScrollTarget = infiniteScroll.target


const handleUpvote = async (postId: number) => {
  try {
    await postStore.upvotePost(postId)
  } catch (error: any) {
    toast.error(error.response?.data?.message || error.message || '投票失败')
  }
}

const handleDownvote = async (postId: number) => {
  try {
    await postStore.downvotePost(postId)
  } catch (error: any) {
    toast.error(error.response?.data?.message || error.message || '投票失败')
  }
}

const handleSave = async (postId: number) => {
  try {
    await postStore.togglePostSave(postId)
    toast.success('帖子收藏状态已更新')
  } catch (error: any) {
    toast.error(error.response?.data?.message || error.message || '收藏失败')
  }
}
</script>
