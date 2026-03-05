<template>
  <div class="max-w-4xl mx-auto">
    <div class="flex items-center justify-between mb-6">
      <div>
        <h1 class="text-2xl font-bold text-foreground">我的收藏</h1>
        <p class="text-muted-foreground mt-1">你保存的所有帖子</p>
      </div>

      <div class="flex items-center space-x-2">
        <Select v-model="sortBy">
          <SelectTrigger class="w-[120px] border-border">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="saved_time">按收藏时间</SelectItem>
            <SelectItem value="votes">按点赞数</SelectItem>
            <SelectItem value="comments">按评论数</SelectItem>
          </SelectContent>
        </Select>
      </div>
    </div>

    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="savedPosts.length === 0" class="text-center py-12">
      <Bookmark class="mx-auto h-12 w-12 text-gray-400 dark:text-muted mb-4" />
      <h2 class="text-xl font-semibold text-foreground mb-2">还没有收藏任何帖子</h2>
      <p class="text-muted-foreground mb-6">当你看到喜欢的内容时，点击收藏按钮来保存它们</p>
      <router-link to="/"
        class="inline-flex items-center px-4 py-2 bg-primary text-primary-foreground text-sm font-medium rounded-lg hover:bg-green-700 transition-colors">
        浏览帖子
      </router-link>
    </div>

    <div v-else class="space-y-4">
      <PostCard v-for="post in savedPosts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
        @save="handleSave" />

      <div v-if="hasMore" class="flex justify-center py-6">
        <Button @click="loadMore" :disabled="isLoadingMore">
          <span v-if="isLoadingMore" class="flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
            加载中...
          </span>
          <span v-else>加载更多</span>
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { Bookmark } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import { usePostStore } from '@/stores/post'
import { useAuthStore } from '@/stores/auth'
import type { Post } from '@/types/entities'
import { Button } from '@/components/ui/button'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import * as userApi from '@/api/user'
import type { PostListItemDTO } from '@/types/api'

const postStore = usePostStore()
const authStore = useAuthStore()

const savedPosts = ref<Post[]>([])
const sortBy = ref('saved_time')
const isLoading = ref(true)
const isLoadingMore = ref(false)
const hasMore = ref(false)
const currentPage = ref(1)
const pageSize = 10

// 获取排序字段
const getSortField = computed(() => {
  switch (sortBy.value) {
    case 'votes':
      return { sort_by: 'top' as const }
    case 'comments':
      return { sort_by: 'hot' as const }
    default:
      return { sort_by: 'new' as const } // 按收藏时间（最新）
  }
})

watch(sortBy, () => {
  loadSavedPosts()
})

onMounted(async () => {
  await loadSavedPosts()
})

/**
 * 将后端 PostListItemDTO 转换为前端 Post 实体
 */
function convertPostDTOToEntity(dto: PostListItemDTO): Post {
  return {
    id: dto.id,
    title: dto.title,
    content: dto.summary || '',
    summary: dto.summary,
    user: dto.user ? {
      id: dto.user.id,
      username: dto.user.username,
      avatar: dto.user.avatar,
      karma: dto.user.karma,
      is_verified: dto.user.is_verified,
    } : {
      id: 0,
      username: 'Unknown',
      karma: 0,
      is_verified: false,
    },
    community: dto.community ? {
      id: dto.community.id,
      name: dto.community.name,
      title: dto.community.name,
      display_name: dto.community.name,
      description: dto.community.description || '',
      subscribers: dto.community.subscribers,
      member_count: dto.community.subscribers,
      is_private: dto.community.is_private,
      owner_id: 0,
      created_at: '',
    } : undefined,
    created_at: dto.created_at,
    vote_count: dto.score || 0,
    score: dto.score,
    comment_count: dto.comment_count,
    view_count: dto.view_count,
    user_vote: dto.user_vote,
    is_saved: dto.is_saved,
    is_pinned: dto.is_pinned,
    status: dto.status,
  }
}

const loadSavedPosts = async () => {
  try {
    if (!authStore.user) {
      console.error('User not logged in')
      savedPosts.value = []
      return
    }

    isLoading.value = true
    currentPage.value = 1

    const response = await userApi.getSavedPosts(authStore.user.username, {
      page: currentPage.value,
      page_size: pageSize,
      ...getSortField.value,
    })

    savedPosts.value = (response.data || []).map(convertPostDTOToEntity)
    hasMore.value = response.pagination?.has_next || false

  } catch (error) {
    console.error('Failed to load saved posts:', error)
    savedPosts.value = []
  } finally {
    isLoading.value = false
  }
}

const loadMore = async () => {
  try {
    if (!hasMore.value || !authStore.user) return

    isLoadingMore.value = true
    currentPage.value++

    const response = await userApi.getSavedPosts(authStore.user.username, {
      page: currentPage.value,
      page_size: pageSize,
      ...getSortField.value,
    })

    const morePosts = (response.data || []).map(convertPostDTOToEntity)
    savedPosts.value.push(...morePosts)
    hasMore.value = response.pagination?.has_next || false

  } catch (error) {
    console.error('Failed to load more saved posts:', error)
    currentPage.value--
  } finally {
    isLoadingMore.value = false
  }
}

const handleUpvote = async (postId: number) => {
  try {
    await postStore.upvotePost(postId)
    // Update the post in saved posts
  } catch (error) {
    console.error('Failed to upvote post:', error)
  }
  const post = savedPosts.value.find(p => p.id === postId)
  if (post) {
    post.vote_count += post.user_vote === 1 ? -1 : 1
    post.user_vote = post.user_vote === 1 ? 0 : 1
  }
}

const handleDownvote = async (postId: number) => {
  try {
    await postStore.downvotePost(postId)
    // Update the post in saved posts
  } catch (error) {
    console.error('Failed to downvote post:', error)
  }
  const post = savedPosts.value.find(p => p.id === postId)
  if (post) {
    post.vote_count += post.user_vote === -1 ? 1 : -1
    post.user_vote = post.user_vote === -1 ? 0 : -1
  }
}

const handleSave = async (postId: number) => {
  try {
    await postStore.togglePostSave(postId)
    // Remove from saved posts when unsaved
  } catch (error) {
    console.error('Failed to save post:', error)
  }
  const post = savedPosts.value.find(p => p.id === postId)
  if (post && !post.is_saved) {
    savedPosts.value = savedPosts.value.filter(p => p.id !== postId)
  }
}
</script>