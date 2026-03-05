<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <div>
        <h1 class="text-xl sm:text-2xl font-bold text-foreground">热门帖子</h1>
        <p class="text-muted-foreground mt-1 text-sm sm:text-base">当前最受欢迎的讨论</p>
      </div>
      <div class="flex items-center space-x-2">
        <Button
          class="bg-primary hover:bg-primary/90 text-primary-foreground h-9 w-9 p-0 shadow-sm hover:shadow-md transition-all duration-200 hover:-translate-y-0.5"
          as-child>
          <router-link to="/create-post" class="flex items-center justify-center">
            <Plus class="w-4 h-4" />
          </router-link>
        </Button>
        <Select v-model="timeRange" @update:modelValue="handleTimeRangeChange">
          <SelectTrigger class="w-[100px] border-border">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectLabel>范围</SelectLabel>
              <SelectItem value="day">今天</SelectItem>
              <SelectItem value="week">本周</SelectItem>
              <SelectItem value="month">本月</SelectItem>
              <SelectItem value="year">今年</SelectItem>
              <SelectItem value="all">全部</SelectItem>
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
        <TrendingUp class="mx-auto h-12 w-12 mb-4 opacity-50" />
        <h3 class="text-lg font-medium mb-2">没有热门帖子</h3>
        <p class="text-sm">当前时间段内还没有热门内容</p>
      </div>
    </div>

    <div v-else class="space-y-3">
      <PostCard v-for="post in posts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
        @save="handleSave" />

      <!-- Infinite Scroll Sentinel -->
      <div ref="infiniteScrollTarget" class="py-4 flex justify-center min-h-[50px] w-full">
        <Loader2 v-if="isLoadingMore" class="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { TrendingUp, Plus } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import { usePostStore } from '@/stores/post'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { useInfiniteScroll } from '@/composables/useInfiniteScroll'

const postStore = usePostStore()
const timeRange = ref<'day' | 'week' | 'month' | 'year' | 'all'>('day')
const isLoading = computed(() => postStore.getLoadingForView('hot', timeRange.value))
const isLoadingMore = ref(false)

const posts = computed(() => postStore.getPostsForView('hot', timeRange.value))
const hasMore = computed(() => postStore.getHasMoreForView('hot', timeRange.value))

onMounted(async () => {
  if (posts.value.length === 0) {
    await loadPosts()
  }
})

const loadPosts = async () => {
  try {
    await postStore.fetchPosts({
      sort: 'hot',
      time_range: timeRange.value as any
    })
  } catch (error) {
    console.error('Failed to load hot posts:', error)
  }
}

const loadMore = async (): Promise<boolean> => {
  if (isLoadingMore.value || !hasMore.value) return false

  try {
    const previousCount = posts.value.length
    isLoadingMore.value = true
    await postStore.fetchMorePosts({
      sort: 'hot',
      time_range: timeRange.value as any
    })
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

const handleTimeRangeChange = () => {
  // 清除当前视图的帖子数据，确保显示新时间范围的结果
  postStore.clearPostsForView('hot', timeRange.value)
  loadPosts()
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
