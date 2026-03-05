<template>
  <div class="max-w-4xl mx-auto">
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="currentPost" class="space-y-6">
      <!-- Post Content -->
      <div class="bg-card rounded-lg shadow-sm border border-border p-6">
        <h1 class="text-2xl font-bold text-foreground mb-2">
          {{ currentPost.title }}
        </h1>

        <!-- Tags -->
        <div v-if="currentPost.tags && currentPost.tags.length > 0" class="flex items-center flex-wrap gap-2 mb-4">
          <router-link v-for="tag in currentPost.tags" :key="typeof tag === 'object' ? tag.id : tag"
            :to="getTagLink(tag)"
            class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 dark:bg-green-900/30 text-green-800 dark:text-green-300 hover:bg-green-200 dark:hover:bg-green-800/50 transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none">
            {{ typeof tag === 'object' ? tag.name : tag }}
          </router-link>
        </div>

        <div class="flex items-center justify-between mb-6">
          <div class="flex items-center space-x-2 text-sm text-muted-foreground">
            <router-link v-if="currentPost.community" :to="`/g/${currentPost.community.name}`"
              class="font-medium text-primary hover:text-green-700 dark:hover:text-green-300">
              g/{{ currentPost.community.name }}
            </router-link>
            <span v-if="currentPost.community">•</span>
            <span>由</span>
            <router-link :to="`/user/${currentPost.user.username}`" class="text-foreground hover:text-primary">
              u/{{ currentPost.user.username }}
            </router-link>
            <span>发布于</span>
            <TimeDisplay :date="currentPost.created_at" />
          </div>

          <Tooltip>
            <TooltipTrigger as-child>
              <div
                class="flex items-center space-x-1 text-sm text-muted-foreground cursor-help focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none rounded-sm"
                tabindex="0" :aria-label="`${currentPost.view_count} 次浏览`">
                <Eye class="w-4 h-4" />
                <span>{{ formatViewCount(currentPost.view_count) }}</span>
              </div>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ currentPost.view_count }} 次浏览</p>
            </TooltipContent>
          </Tooltip>
        </div>

        <!-- Content Blocks -->
        <div v-if="currentPost.contentBlocks && currentPost.contentBlocks.length > 0" class="mb-6">
          <ContentBlockRenderer :content-blocks="currentPost.contentBlocks" :post-id="currentPost.id"
            :user-vote="currentPost.user_vote" @vote="handlePollVote" @remove-vote="handlePollRemoveVote" />
        </div>

        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-4">
            <div class="flex items-center bg-muted rounded-full">
              <Button @click="handleUpvote" variant="ghost" size="sm" aria-label="点赞"
                :aria-pressed="currentPost.user_vote === 1" :class="[
                  'p-2 rounded-l-full transition-colors',
                  (currentPost.user_vote === 1)
                    ? 'text-orange-500 bg-orange-50 dark:bg-orange-900/30'
                    : 'text-muted-foreground hover:text-orange-500 hover:bg-orange-50 dark:hover:bg-orange-900/30'
                ]">
                <ArrowUp class="w-5 h-5" />
              </Button>

              <span :class="[
                'px-3 text-sm font-medium',
                (currentPost.user_vote === 1) ? 'text-orange-500' :
                  (currentPost.user_vote === -1) ? 'text-blue-500' : 'text-foreground'
              ]">
                {{ formatVotes(currentPost.vote_count) }}
              </span>

              <Button @click="handleDownvote" variant="ghost" size="sm" aria-label="点踩"
                :aria-pressed="currentPost.user_vote === -1" :class="[
                  'p-2 rounded-r-full transition-colors',
                  (currentPost.user_vote === -1)
                    ? 'text-blue-500 bg-blue-50 dark:bg-blue-900/30'
                    : 'text-muted-foreground hover:text-blue-500 hover:bg-blue-50 dark:hover:bg-blue-900/30'
                ]">
                <ArrowDown class="w-5 h-5" />
              </Button>
            </div>

            <Button @click="sharePost" variant="ghost" size="sm"
              class="flex items-center space-x-2 text-muted-foreground hover:text-primary transition-colors px-3 py-2 rounded-lg hover:bg-green-50 dark:hover:bg-green-900/30">
              <Share class="w-4 h-4" />
              <span class="text-sm">分享</span>
            </Button>

            <Button @click="handleSave" variant="ghost" size="sm" :class="[
              'flex items-center space-x-2 transition-colors px-3 py-2 rounded-lg',
              (currentPost.is_saved)
                ? 'text-yellow-600 dark:text-yellow-400 bg-yellow-50 dark:bg-yellow-900/30 hover:text-yellow-700 dark:hover:text-yellow-300 hover:bg-yellow-100 dark:hover:bg-yellow-900/50'
                : 'text-muted-foreground hover:text-yellow-600 dark:hover:text-yellow-400 hover:bg-yellow-50 dark:hover:bg-yellow-900/30'
            ]">
              <Bookmark class="w-4 h-4" :fill="currentPost.is_saved ? 'currentColor' : 'none'" />
              <span class="text-sm">{{ currentPost.is_saved ? '已收藏' : '收藏' }}</span>
            </Button>
          </div>

          <!-- 更多操作菜单 - 仅创建者可见 -->
          <DropdownMenu v-if="isAuthor">
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="sm"
                class="h-auto p-2 text-muted-foreground hover:text-gray-600 dark:hover:text-gray-300">
                <MoreHorizontal class="w-5 h-5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @click="showDeleteDialog"
                class="text-red-600 dark:text-red-400 focus:text-red-600 dark:focus:text-red-400">
                <Trash2 class="w-4 h-4 mr-2" />
                删除帖子
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>

      <!-- Comments Section -->
      <div id="comments" class="bg-card rounded-lg shadow-sm border border-border p-6">
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-xl font-semibold text-foreground">
            {{ comments.length }} 条评论
          </h2>
          <Select v-model="commentSort">
            <SelectTrigger class="w-32" aria-label="评论排序">
              <SelectValue placeholder="排序方式" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="best">最佳</SelectItem>
              <SelectItem value="new">最新</SelectItem>
              <SelectItem value="old">最早</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- New Comment Form -->
        <div class="mb-6">
          <Textarea v-model="newComment" placeholder="写下你的评论..." :rows="3"
            class="mb-3 bg-background border border-border" @keydown.meta.enter.prevent="submitComment"
            @keydown.ctrl.enter.prevent="submitComment" />
          <div class="flex justify-between items-center">
            <span class="text-xs text-muted-foreground hidden sm:inline-block ml-1">
              按 <kbd
                class="px-1 py-0.5 rounded bg-muted border border-border font-sans text-[10px] font-medium text-foreground">Ctrl</kbd>
              + <kbd
                class="px-1 py-0.5 rounded bg-muted border border-border font-sans text-[10px] font-medium text-foreground">Enter</kbd>
              发送
            </span>
            <div class="flex-1"></div>
            <Button @click="submitComment" :disabled="isSubmittingComment || !newComment.trim()"
              class="bg-primary hover:bg-primary/90 text-primary-foreground">
              <span v-if="isSubmittingComment" class="flex items-center">
                <div class="animate-spin rounded-full h-4 w-4 border-2 border-white border-t-transparent mr-2"></div>
                提交中...
              </span>
              <span v-else>发表评论</span>
            </Button>
          </div>
        </div>

        <!-- Comments List -->
        <div class="space-y-4">
          <CommentItem v-for="comment in sortedComments" :key="comment.id" :comment="comment" @reply="handleReply"
            @upvote="handleCommentUpvote" @downvote="handleCommentDownvote" />
        </div>
      </div>
    </div>

    <div v-else class="text-center py-12">
      <AlertTriangle class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-4" />
      <h2 class="text-xl font-semibold text-card-foreground mb-2">帖子不存在</h2>
      <p class="text-muted-foreground">抱歉，找不到这个帖子。</p>
      <Button as-child class="mt-4" variant="outline">
        <router-link to="/">返回首页</router-link>
      </Button>
    </div>

    <!-- 删除确认对话框 -->
    <ConfirmDialog v-if="currentPost" v-model:isOpen="isDeleteDialogOpen" title="删除帖子"
      :description="`确定要删除帖子「${currentPost.title}」吗？删除后无法恢复。`" :isLoading="isDeleting" @confirm="handleDeletePost" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  ArrowUp,
  ArrowDown,
  Share,
  Bookmark,
  AlertTriangle,
  Trash2,
  MoreHorizontal,
  Eye
} from 'lucide-vue-next'
import CommentItem from '@/components/CommentItem.vue'
import ContentBlockRenderer from '@/components/common/ContentBlockRenderer.vue'
import TimeDisplay from '@/components/TimeDisplay.vue'
import { formatVotes, formatViewCount } from '@/lib/utils'
import { usePostStore } from '@/stores/post'
import { useAuthStore } from '@/stores/auth'
import { useCommentList, useComment, useCommentVote } from '@/composables/useComment'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { toast } from 'vue-sonner'
import { deletePost } from '@/api/post'
import { useRouter } from 'vue-router'

const getTagLink = (tag: string | { id: number; name: string }) => {
  if (typeof tag === 'object') {
    return `/tags/${tag.id}`
  }
  return `/search?q=${encodeURIComponent(tag)}`
}

const emit = defineEmits<{
  upvote: [postId: number]
  downvote: [postId: number]
  save: [postId: number]
  deleted: [postId: number]
}>()

const route = useRoute()
const router = useRouter()
const postStore = usePostStore()
const authStore = useAuthStore()

const isLoading = ref(true)
const newComment = ref('')
const commentSort = ref('best')

// 删除相关状态
const isDeleteDialogOpen = ref(false)
const isDeleting = ref(false)

const postId = computed(() => Number(route.params.id))
const currentPost = computed(() => postStore.currentPost)

// 检查当前用户是否是帖子作者
const isAuthor = computed(() => {
  return authStore.user && currentPost.value &&
    authStore.user.id === currentPost.value.user.id
})

// 使用评论相关的 composables
const { comments, fetchComments } = useCommentList(postId.value)
const { createComment, isSubmitting: isSubmittingComment } = useComment()
const { upvote: upvoteComment, downvote: downvoteComment } = useCommentVote()

onMounted(async () => {
  await loadPost()
})

// Watch for route changes to reload post when navigating to different posts
watch(() => route.params.id, async (newId, oldId) => {
  if (newId && newId !== oldId) {
    await loadPost()
  }
}, { immediate: false })

const loadPost = async () => {
  try {
    isLoading.value = true
    // Clear previous post to ensure clean state
    await postStore.fetchPost(postId.value)
    // Load comments using real API
    await loadComments()
  } catch (error) {
    console.error('Failed to load post:', error)
    toast.error('加载帖子失败，请稍后重试')
  } finally {
    isLoading.value = false
  }
}

// Load comments from API
const loadComments = async () => {
  try {
    // 映射排序选项: best -> hot, new -> new, old -> old
    const sortBy = commentSort.value === 'best' ? 'hot' : commentSort.value
    await fetchComments({ sort_by: sortBy as any })
  } catch (error) {
    console.error('Failed to load comments:', error)
    toast.error('加载评论失败，请稍后重试')
  }
}

// Watch for comment sort changes to reload comments
watch(commentSort, async () => {
  await loadComments()
})

const sortedComments = computed(() => {
  const sorted = [...comments.value]
  if (commentSort.value === 'new') {
    return sorted.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
  } else if (commentSort.value === 'old') {
    return sorted.sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())
  } else { // best
    return sorted.sort((a, b) => (b.score || b.vote_count || 0) - (a.score || a.vote_count || 0))
  }
})

const submitComment = async () => {
  if (!newComment.value.trim()) return

  if (!authStore.isAuthenticated) {
    toast.error('请先登录再发表评论')
    return
  }

  try {
    // 使用 API 创建评论
    const comment = await createComment(postId.value, {
      content: newComment.value.trim()
    })

    // Add comment to list at the beginning
    if (comment) {
      comments.value.unshift(comment)
    }

    // Reset form
    newComment.value = ''

    toast.success('评论发表成功')
  } catch (error: any) {
    console.error('Failed to submit comment:', error)
    toast.error(error.response?.data?.message || error.message || '发表评论失败，请稍后重试')
  }
}

const handleUpvote = async () => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录')
    return
  }

  if (!currentPost.value) return

  try {
    await postStore.upvotePost(currentPost.value.id)
  } catch (error) {
    console.error('Failed to upvote post:', error)
    toast.error('投票失败，请稍后重试')
  }
}

const handleDownvote = async () => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录')
    return
  }

  if (!currentPost.value) return

  try {
    await postStore.downvotePost(currentPost.value.id)
  } catch (error) {
    console.error('Failed to downvote post:', error)
    toast.error('投票失败，请稍后重试')
  }
}

const handleSave = async () => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录')
    return
  }

  if (!currentPost.value) return

  try {
    await postStore.togglePostSave(currentPost.value.id)
  } catch (error) {
    console.error('Failed to save post:', error)
    toast.error('收藏失败，请稍后重试')
  }
}

const handleReply = (commentId: number) => {
  // TODO: Implementation for replying to a comment
  console.log('Replying to comment ID:', commentId)
  toast.info('回复功能即将推出')
}

const handleCommentUpvote = async (commentId: number) => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录')
    return
  }

  try {
    const comment = comments.value.find(c => c.id === commentId)
    const currentVote = comment?.user_vote

    // 调用 API
    const result = await upvoteComment(commentId, currentVote)

    // 更新本地评论状态
    if (comment) {
      comment.score = result.score
      comment.vote_count = result.score
      comment.user_vote = result.user_vote
    }
  } catch (error: any) {
    console.error('Failed to upvote comment:', error)
    toast.error(error.response?.data?.message || error.message || '投票失败')
  }
}

const handleCommentDownvote = async (commentId: number) => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录')
    return
  }

  try {
    const comment = comments.value.find(c => c.id === commentId)
    const currentVote = comment?.user_vote

    // 调用 API
    const result = await downvoteComment(commentId, currentVote)

    // 更新本地评论状态
    if (comment) {
      comment.score = result.score
      comment.vote_count = result.score
      comment.user_vote = result.user_vote
    }
  } catch (error: any) {
    console.error('Failed to downvote comment:', error)
    toast.error(error.response?.data?.message || error.message || '投票失败')
  }
}

const sharePost = async () => {
  if (!currentPost.value) return

  const url = window.location.href

  // 获取分享文本
  let shareText = ''
  if (currentPost.value.contentBlocks && currentPost.value.contentBlocks.length > 0) {
    // 从contentBlocks中提取文本内容
    const textBlocks = currentPost.value.contentBlocks.filter((block: any) => block.type === 'text' && block.content)
    if (textBlocks.length > 0) {
      shareText = textBlocks.map((block: any) => block.content).join(' ').substring(0, 100)
      if (shareText.length === 100) shareText += '...'
    }
  }

  // 优先使用浏览器原生分享 API
  if (navigator.share) {
    try {
      console.log('Trying navigator.share...')
      await navigator.share({
        title: currentPost.value.title,
        text: shareText,
        url: url
      })
      return
    } catch (err: unknown) {
      // 如果是用户取消分享，不做任何操作
      if (err instanceof Error && err.name === 'AbortError') {
        return
      }
      // 其他错误则继续执行降级处理
      console.log('Web Share API error, falling back to clipboard:', err)
    }
  }

  // 降级处理：复制到剪贴板
  try {
    console.log('Trying clipboard.writeText...')
    await navigator.clipboard.writeText(url)
    toast.success('链接已复制到剪贴板')
  } catch (err: unknown) {
    console.error('复制失败:', err)
    // 最后的降级：提示用户手动复制
    prompt('复制失败，请手动复制链接：', url)
  }
}

// 处理投票块投票
const handlePollVote = async (_optionId: string | number) => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录再投票')
    return
  }

  try {
    // 这里需要实现投票API调用
    // 暂时只显示成功消息，实际需要调用后端API
    toast.success('投票成功！')

    // 更新本地状态（临时方案）
    // 实际应该重新获取帖子数据
  } catch (error: any) {
    console.error('投票失败:', error)
    toast.error(error.response?.data?.message || '投票失败，请重试')
  }
}

// 处理取消投票
const handlePollRemoveVote = async () => {
  if (!authStore.isAuthenticated) {
    toast.error('请先登录再操作')
    return
  }

  try {
    // 这里需要实现取消投票API调用
    // 暂时只显示成功消息，实际需要调用后端API
    toast.success('已取消投票')

    // 更新本地状态（临时方案）
    // 实际应该重新获取帖子数据
  } catch (error: any) {
    console.error('取消投票失败:', error)
    toast.error(error.response?.data?.message || '取消投票失败，请重试')
  }
}

// 显示删除对话框
const showDeleteDialog = () => {
  isDeleteDialogOpen.value = true
}

// 处理删除帖子
const handleDeletePost = async () => {
  if (!currentPost.value) return

  try {
    isDeleting.value = true
    const postId = currentPost.value.id

    console.log('正在删除帖子:', postId)
    await deletePost(postId)
    console.log('帖子删除成功:', postId)

    // 从store中删除帖子数据
    if (postStore.postsById[postId]) {
      delete postStore.postsById[postId]
    }

    // 清除当前帖子引用
    postStore.currentPost = null

    toast.success('帖子已删除')
    isDeleteDialogOpen.value = false

    // 跳转到首页
    await router.push('/')
  } catch (error: any) {
    console.error('删除帖子失败:', error)
    const errorMessage = error.response?.data?.message || error.message || '删除帖子失败，请稍后重试'
    console.error('错误详情:', errorMessage)
    toast.error(errorMessage)
  } finally {
    isDeleting.value = false
  }
}
</script>