<template>
    <div class="p-4 sm:p-6">
        <div v-if="userComments.length === 0" class="text-center py-12">
            <div class="inline-flex items-center justify-center w-16 h-16 bg-muted rounded-full mb-4">
                <MessageCircle class="h-8 w-8 text-muted-foreground" />
            </div>
            <h3 class="text-lg font-medium text-foreground mb-2">还没有评论</h3>
            <p class="text-sm text-muted-foreground max-w-md mx-auto">
                这位用户还没有发表任何评论，当他们开始参与讨论时会在这里显示。
            </p>
        </div>

        <div v-else class="space-y-3 sm:space-y-4">
            <div v-for="comment in userComments" :key="comment.id"
                class="group bg-card border border-border rounded-xl hover:border-green-200 dark:hover:border-green-700 transition-colors py-2 px-3">
                <!-- 评论内容区域 -->
                <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2 sm:gap-3">
                    <!-- 左侧内容 -->
                    <div class="flex-1 min-w-0">
                        <!-- 帖子和时间信息 -->
                        <div class="flex items-center gap-2 text-xs text-muted-foreground mb-2">
                            <div class="flex items-center gap-1.5">
                                <MessageCircle class="h-3.5 w-3.5" />
                                <span>评论了</span>
                            </div>
                            <router-link :to="`/post/${comment.post_id}`"
                                class="font-medium text-blue-600 dark:text-blue-400 hover:text-blue-700 dark:hover:text-blue-300 truncate transition-colors">
                                {{ comment.post?.title || '未知帖子' }}
                            </router-link>
                            <span>•</span>
                            <TimeDisplay :date="comment.created_at" />
                            <span v-if="comment.depth > 0" class="inline-flex items-center gap-1">
                                <span class="text-muted-foreground">•</span>
                                <span class="text-muted-foreground">回复</span>
                            </span>
                        </div>

                        <!-- 评论内容 -->
                        <div class="relative">
                            <p ref="commentContent"
                                class="text-sm sm:text-base text-foreground leading-relaxed wrap-break-word" :class="{
                                    'line-clamp-3': shouldTruncate(comment.content) && !expandedComments.includes(comment.id),
                                    'line-clamp-none': !shouldTruncate(comment.content) || expandedComments.includes(comment.id)
                                }">
                                {{ comment.content }}
                            </p>
                            <button v-if="shouldTruncate(comment.content)" @click="toggleExpand(comment.id)"
                                class="text-xs text-primary hover:text-green-700 dark:hover:text-green-300 font-medium mt-2 transition-colors">
                                {{ expandedComments.includes(comment.id) ? '收起' : '展开全文' }}
                            </button>
                        </div>
                    </div>

                    <!-- 右侧互动统计 -->
                    <div class="flex items-center gap-3 text-xs text-muted-foreground shrink-0">
                        <div class="flex items-center gap-1">
                            <svg class="w-4 h-4" :class="comment.vote_count > 0 ? 'text-red-500 dark:text-red-400' : ''"
                                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                                    d="M14 10h4.764a2 2 0 011.789 2.894l-3.5 7A2 2 0 0115.263 21h-4.017c-.163 0-.326-.02-.485-.06L7 20m7-10V5a2 2 0 00-2-2h-.095c-.5 0-.905.405-.905.905 0 .714-.211 1.412-.608 2.006L7 11v9m7-10h-2M7 20H5a2 2 0 01-2-2v-6a2 2 0 012-2h2.5" />
                            </svg>
                            <span>{{ comment.vote_count || 0 }}</span>
                        </div>
                        <div v-if="comment.children_count > 0" class="flex items-center gap-1">
                            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2"
                                    d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
                            </svg>
                            <span>{{ comment.children_count }}</span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { MessageCircle } from 'lucide-vue-next'
import TimeDisplay from '@/components/TimeDisplay.vue'
import type { Comment } from '@/types/entities'

interface Props {
    userComments: Comment[]
}

defineProps<Props>()

// 展开状态管理
const expandedComments = ref<number[]>([])

// 判断是否需要截断文本
const shouldTruncate = (content: string): boolean => {
    // 如果文本超过150个字符，就显示展开/收起按钮
    return content.length > 150
}

// 切换展开状态
const toggleExpand = (commentId: number) => {
    const index = expandedComments.value.indexOf(commentId)
    if (index > -1) {
        expandedComments.value.splice(index, 1)
    } else {
        expandedComments.value.push(commentId)
    }
}
</script>

<style scoped>
.line-clamp-3 {
    display: -webkit-box;
    display: -moz-box;
    display: box;
    -webkit-line-clamp: 3;
    -moz-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    -moz-box-orient: vertical;
    box-orient: vertical;
    overflow: hidden;
}

.line-clamp-none {
    display: block;
    -webkit-line-clamp: unset;
    -moz-line-clamp: unset;
    line-clamp: unset;
    -webkit-box-orient: unset;
    -moz-box-orient: unset;
    box-orient: unset;
}
</style>