<template>
    <div class="p-4 sm:p-6">
        <div v-if="userPosts.length === 0" class="text-center py-8">
            <FileText class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
            <p class="text-muted-foreground">还没有发布任何帖子</p>
        </div>

        <div v-else class="space-y-4">
            <PostCard v-for="post in userPosts" :key="post.id" :post="post" @upvote="handleUpvote"
                @downvote="handleDownvote" @save="handleSave" />
        </div>
    </div>
</template>

<script setup lang="ts">
import { FileText } from 'lucide-vue-next'
import PostCard from '@/components/PostCard.vue'
import type { Post } from '@/types/entities'

interface Props {
    userPosts: Post[]
}

defineProps<Props>()

const emit = defineEmits<{
    upvote: [postId: number]
    downvote: [postId: number]
    save: [postId: number]
}>()

const handleUpvote = (postId: number) => {
    emit('upvote', postId)
}

const handleDownvote = (postId: number) => {
    emit('downvote', postId)
}

const handleSave = (postId: number) => {
    emit('save', postId)
}
</script>