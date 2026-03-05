<template>
  <div class="flex items-start gap-3 p-3 sm:p-4 rounded-lg border cursor-pointer transition-colors group" :class="[
    !notification.isRead
      ? 'border-green-500 dark:border-green-400 bg-green-50 dark:bg-green-900/20'
      : 'bg-card border-border hover:border-green-200 dark:hover:border-green-700'
  ]" @click="handleClick">
    <!-- 通知图标 -->
    <div class="shrink-0">
      <div class="w-9 h-9 sm:w-10 sm:h-10 rounded-full flex items-center justify-center" :class="iconClasses">
        <component :is="notificationIcon" class="h-4 w-4 sm:h-5 sm:w-5" />
      </div>
    </div>

    <!-- 通知内容 -->
    <div class="flex-1 min-w-0">
      <div class="flex items-start justify-between gap-2 mb-1">
        <h4 class="font-medium text-sm text-foreground leading-tight line-clamp-1">
          {{ notification.title }}
        </h4>
        <div class="flex items-center gap-1.5 shrink-0">
          <TimeDisplay :date="notification.createdAt" class="text-xs text-muted-foreground" />
          <Badge v-if="isHighPriority"
            class="text-xs px-1.5 py-0 bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400 border-0">
            重要
          </Badge>
        </div>
      </div>

      <p class="text-sm text-muted-foreground line-clamp-2 mb-2">
        {{ notification.content }}
      </p>

      <!-- 相关信息 -->
      <div v-if="relatedInfo" class="flex items-center gap-1 text-xs">
        <span class="text-muted-foreground">{{ relatedInfo.label }}:</span>
        <router-link v-if="relatedInfo.url" :to="relatedInfo.url" @click.stop
          class="text-primary hover:text-green-700 dark:hover:text-green-300 hover:underline truncate max-w-50">
          {{ relatedInfo.text }}
        </router-link>
        <span v-else class="text-muted-foreground truncate">{{ relatedInfo.text }}</span>
      </div>
    </div>

    <!-- 操作按钮 -->
    <div class="flex items-start gap-1 opacity-0 group-hover:opacity-100 focus-within:opacity-100 transition-opacity">
      <Button v-if="!notification.isRead" variant="ghost" size="icon"
        class="h-7 w-7 sm:h-8 sm:w-8 text-muted-foreground hover:text-primary" @click.stop="handleMarkAsRead"
        title="标记为已读" aria-label="标记为已读">
        <Check class="h-3.5 w-3.5 sm:h-4 sm:w-4" />
      </Button>

      <Button variant="ghost" size="icon" class="h-7 w-7 sm:h-8 sm:w-8 text-muted-foreground hover:text-red-500"
        @click.stop="handleDelete" title="删除通知" aria-label="删除通知">
        <Trash2 class="h-3.5 w-3.5 sm:h-4 sm:w-4" />
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import TimeDisplay from '@/components/TimeDisplay.vue'
import {
  Bell,
  FileText,
  MessageSquare,
  ThumbsUp,
  Heart,
  User,
  Star,
  Check,
  Trash2
} from 'lucide-vue-next'
import type { Notification } from '@/stores/notification'

interface Props {
  notification: Notification
}

interface Emits {
  (e: 'mark-read', id: string): void
  (e: 'delete', id: string): void
  (e: 'click', notification: Notification): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

// 计算属性
const isHighPriority = computed(() => {
  // priority > 0 表示高优先级（1=高，2=紧急）
  return (props.notification.priority ?? 0) > 0
})

// 通知图标映射 - 保持原有样式，适配新的数据结构
const notificationIcons = {
  system: Bell,
  new_post: FileText,
  new_comment: MessageSquare,
  post_vote: ThumbsUp,
  comment_vote: Heart,
  welcome: User,
  moderation: Star
}

const notificationIcon = computed(() => {
  // 将新的类型映射到原有的图标
  const typeMapping: Record<string, keyof typeof notificationIcons> = {
    system: 'system',
    comment: 'new_comment',
    vote: 'post_vote'
  }

  const mappedType = typeMapping[props.notification.type] || 'system'
  return notificationIcons[mappedType] || Bell
})

// 图标样式类 - 使用柔和的主题色
const iconClasses = computed(() => {
  const typeClasses: Record<string, string> = {
    system: 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400',
    new_post: 'bg-green-100 dark:bg-green-900/30 text-primary',
    new_comment: 'bg-purple-100 dark:bg-purple-900/30 text-purple-600 dark:text-purple-400',
    post_vote: 'bg-orange-100 dark:bg-orange-900/30 text-orange-600 dark:text-orange-400',
    comment_vote: 'bg-pink-100 dark:bg-pink-900/30 text-pink-600 dark:text-pink-400',
    welcome: 'bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400',
    moderation: 'bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400'
  }

  // 将新的类型映射到原有的样式
  const typeMapping: Record<string, string> = {
    system: 'system',
    comment: 'new_comment',
    vote: 'post_vote'
  }

  const mappedType = typeMapping[props.notification.type] || 'system'
  return typeClasses[mappedType] || typeClasses.system
})

// 相关信息 - 使用新的数据结构
const relatedInfo = computed(() => {
  const { relatedPost, relatedUrl } = props.notification

  if (relatedPost) {
    return {
      label: '帖子',
      text: relatedPost.title || `帖子 #${relatedPost.id}`,
      url: `/posts/${relatedPost.id}`
    }
  }

  if (relatedUrl) {
    // 从 URL 中提取信息
    if (relatedUrl.includes('#comment-')) {
      return {
        label: '评论',
        text: '查看评论',
        url: relatedUrl
      }
    }

    return {
      label: '相关内容',
      text: '查看详情',
      url: relatedUrl
    }
  }

  return null
})

// 事件处理
const handleClick = () => {
  emit('click', props.notification)
}

const handleMarkAsRead = () => {
  emit('mark-read', props.notification.id)
}

const handleDelete = () => {
  emit('delete', props.notification.id)
}
</script>

<style scoped>
.line-clamp-1 {
  overflow: hidden;
  display: -webkit-box;
  display: box;
  -webkit-box-orient: vertical;
  box-orient: vertical;
  -webkit-line-clamp: 1;
  line-clamp: 1;
}

.line-clamp-2 {
  overflow: hidden;
  display: -webkit-box;
  display: box;
  -webkit-box-orient: vertical;
  box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>