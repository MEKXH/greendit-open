<template>
  <div class="border-l-2 border-gray-100 dark:border-border pl-2 sm:pl-4">
    <div class="flex items-start space-x-2 sm:space-x-3">
      <div class="shrink-0">
        <Avatar class="w-6 sm:w-8 h-6 sm:h-8">
          <AvatarImage :src="comment.user.avatar || ''" :alt="comment.user.username" />
          <AvatarFallback class="bg-green-100 text-green-600">
            {{ comment.user.username.charAt(0).toUpperCase() }}
          </AvatarFallback>
        </Avatar>
      </div>

      <div class="flex-1 min-w-0">
        <div class="flex items-center space-x-1 sm:space-x-2 text-xs sm:text-sm text-muted-foreground mb-1 sm:mb-2">
          <router-link :to="`/user/${comment.user.username}`" class="font-medium text-foreground hover:text-primary">
            u/{{ comment.user.username }}
          </router-link>
          <span class="hidden sm:inline">•</span>
          <TimeDisplay :date="comment.created_at" />
          <span v-if="comment.is_edited" class="text-xs text-gray-400 dark:text-muted-foreground">
            (已编辑)
          </span>
        </div>

        <div class="text-foreground mb-2 sm:mb-3">
          <p v-if="!comment.is_deleted" class="whitespace-pre-wrap text-sm sm:text-base">{{ comment.content }}</p>
          <p v-else class="whitespace-pre-wrap text-sm sm:text-base text-gray-400 dark:text-muted-foreground italic">
            [该评论已被删除]
          </p>
        </div>

        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-2 sm:space-x-4">
            <div class="flex items-center bg-muted rounded-full">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button @click="$emit('upvote', comment.id)" variant="ghost" size="sm" aria-label="点赞"
                    :aria-pressed="comment.user_vote === 1" :class="[
                      'p-0.5 sm:p-1 rounded-l-full transition-colors',
                      comment.user_vote === 1
                        ? 'text-orange-500 bg-orange-50 dark:bg-orange-900/30'
                        : 'text-muted-foreground hover:text-orange-500 hover:bg-orange-50 dark:hover:bg-orange-900/30'
                    ]">
                    <ArrowUp class="w-3 sm:w-4 h-3 sm:h-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  <p>点赞</p>
                </TooltipContent>
              </Tooltip>

              <span :class="[
                'px-2 text-xs font-medium',
                comment.user_vote === 1 ? 'text-orange-500' :
                  comment.user_vote === -1 ? 'text-blue-500' : 'text-foreground'
              ]">
                {{ formatVotes(comment.score) }}
              </span>

              <Tooltip>
                <TooltipTrigger as-child>
                  <Button @click="$emit('downvote', comment.id)" variant="ghost" size="sm" aria-label="点踩"
                    :aria-pressed="comment.user_vote === -1" :class="[
                      'p-1 rounded-r-full transition-colors',
                      comment.user_vote === -1
                        ? 'text-blue-500 bg-blue-50 dark:bg-blue-900/30'
                        : 'text-muted-foreground hover:text-blue-500 hover:bg-blue-50 dark:hover:bg-blue-900/30'
                    ]">
                    <ArrowDown class="w-4 h-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  <p>点踩</p>
                </TooltipContent>
              </Tooltip>
            </div>

            <Button variant="ghost" size="sm" @click="$emit('reply', comment.id)" aria-label="回复评论"
              class="h-auto p-1 text-xs text-muted-foreground hover:text-primary font-medium flex items-center space-x-1">
              <MessageCircle class="w-3.5 h-3.5" />
              <span>回复</span>
            </Button>

            <Button variant="ghost" size="sm" @click="shareComment" aria-label="分享评论"
              class="h-auto p-1 text-xs text-muted-foreground hover:text-primary font-medium flex items-center space-x-1">
              <Check v-if="isCopied" class="w-3.5 h-3.5 text-primary" />
              <Share v-else class="w-3.5 h-3.5" />
              <span>{{ isCopied ? '已复制' : '分享' }}</span>
            </Button>
          </div>

          <!-- 更多操作菜单 - 仅创建者可见 -->
          <DropdownMenu v-if="isAuthor">
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="sm"
                class="h-auto p-0.5 sm:p-1 text-muted-foreground hover:text-gray-600 dark:hover:text-gray-300">
                <MoreHorizontal class="w-3 sm:w-4 h-3 sm:h-4" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @click="showDeleteDialog"
                class="text-red-600 dark:text-red-400 focus:text-red-600 dark:focus:text-red-400">
                <Trash2 class="w-4 h-4 mr-2" />
                删除评论
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>

        <!-- Nested comments -->
        <div v-if="comment.replies && comment.replies.length > 0" class="mt-4 space-y-3">
          <CommentItem v-for="childComment in comment.replies" :key="childComment.id" :comment="childComment"
            @upvote="$emit('upvote', $event)" @downvote="$emit('downvote', $event)" @reply="$emit('reply', $event)" />
        </div>
      </div>
    </div>
  </div>

  <!-- 删除确认对话框 -->
  <ConfirmDialog v-model:isOpen="isDeleteDialogOpen" title="删除评论" description="确定要删除这条评论吗？删除后无法恢复。"
    :isLoading="isDeleting" @confirm="handleDeleteComment" />
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { ArrowUp, ArrowDown, Trash2, MoreHorizontal, MessageCircle, Share, Check } from 'lucide-vue-next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import TimeDisplay from '@/components/TimeDisplay.vue'
import { formatVotes } from '@/lib/utils'
import type { Comment } from '@/types/entities'
import { toast } from 'vue-sonner'
import { useAuthStore } from '@/stores/auth'

interface Props {
  comment: Comment
}

const props = defineProps<Props>()
const authStore = useAuthStore()

// 删除相关状态
const isDeleteDialogOpen = ref(false)
const isDeleting = ref(false)
const isCopied = ref(false)

const emit = defineEmits<{
  upvote: [commentId: number]
  downvote: [commentId: number]
  reply: [commentId: number]
  deleted: [commentId: number]
}>()

// 检查当前用户是否是评论作者
const isAuthor = computed(() => {
  return authStore.user && props.comment.user &&
    authStore.user.id === props.comment.user.id
})

const shareComment = async () => {
  const url = `${window.location.origin}${window.location.pathname}#comment-${props.comment.id}`

  // 优先使用浏览器原生分享 API
  if (navigator.share) {
    try {
      await navigator.share({
        title: `来自 u/${props.comment.user.username} 的评论`,
        text: props.comment.content.substring(0, 100) + '...',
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
    await navigator.clipboard.writeText(url)
    isCopied.value = true
    setTimeout(() => {
      isCopied.value = false
    }, 2000)
    toast.success('评论链接已复制到剪贴板')
  } catch (err) {
    console.error('复制失败:', err)
    toast.error('复制失败，请手动复制链接')
  }
}

// 显示删除对话框
const showDeleteDialog = () => {
  isDeleteDialogOpen.value = true
}

// 处理删除评论 - 通过 emit 交由父组件处理
const handleDeleteComment = () => {
  emit('deleted', props.comment.id)
  isDeleteDialogOpen.value = false
}
</script>