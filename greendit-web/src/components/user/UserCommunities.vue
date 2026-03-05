<template>
    <div class="p-4 sm:p-6">
        <div class="space-y-6">
            <!-- 创建的社区 -->
            <div>
                <div class="flex items-center justify-between mb-4">
                    <h3 class="text-lg font-semibold">创建的社区</h3>
                    <button v-if="ownedCommunities.length > 5" @click="$emit('toggleOwnedExpanded')"
                        class="text-sm text-primary hover:text-green-700 dark:hover:text-green-300 transition-colors">
                        {{ showAllOwned ? '收起' : `查看全部 ${ownedCommunities.length}` }}
                    </button>
                </div>

                <div v-if="ownedCommunities.length === 0" class="text-center py-8">
                    <Users class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
                    <p class="text-muted-foreground">还没有创建任何社区</p>
                </div>

                <div v-else class="min-h-48 flex flex-col bg-card rounded-lg border border-border">
                    <div class="max-h-80 overflow-y-auto flex flex-col flex-1">
                        <div v-for="(community, index) in displayedOwnedCommunities" :key="community.id" :class="[
                            'flex items-center p-4 hover:bg-accent transition-colors',
                            index < displayedOwnedCommunities.length - 1 ? 'border-b border-border' : ''
                        ]">
                            <!-- 社区头像 -->
                            <div
                                class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 mr-3">
                                <span class="text-sm font-bold text-primary">
                                    {{ community.name.charAt(0).toUpperCase() }}
                                </span>
                            </div>

                            <!-- 社区信息 -->
                            <div class="min-w-0 flex-1">
                                <router-link :to="`/g/${community.name}`"
                                    class="font-medium text-foreground hover:text-primary transition-colors truncate block">
                                    g/{{ community.name }}
                                </router-link>
                                <p class="text-sm text-muted-foreground truncate">
                                    {{ community.display_name }}
                                </p>
                            </div>

                            <!-- 统计信息 -->
                            <div class="flex items-center space-x-4 text-xs text-muted-foreground ml-4">
                                <span class="flex items-center whitespace-nowrap">
                                    <Users class="w-3 h-3 mr-1" />
                                    {{ formatNumber(community.member_count || 0) }}
                                </span>
                                <span class="hidden sm:block whitespace-nowrap">{{ formatNumber(community.post_count ||
                                    0) }}
                                    帖子</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 加入的社区 -->
            <div>
                <div class="flex items-center justify-between mb-4">
                    <h3 class="text-lg font-semibold">加入的社区</h3>
                    <button v-if="joinedCommunities.length > 5" @click="$emit('toggleJoinedExpanded')"
                        class="text-sm text-primary hover:text-green-700 dark:hover:text-green-300 transition-colors">
                        {{ showAllJoined ? '收起' : `查看全部 ${joinedCommunities.length}` }}
                    </button>
                </div>

                <div v-if="joinedCommunities.length === 0" class="text-center py-8">
                    <Users class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
                    <p class="text-muted-foreground">还没有加入任何社区</p>
                </div>

                <div v-else class="min-h-48 flex flex-col bg-card rounded-lg border border-border">
                    <div class="max-h-80 overflow-y-auto flex flex-col flex-1">
                        <div v-for="(community, index) in displayedJoinedCommunities" :key="community.id" :class="[
                            'flex items-center p-4 hover:bg-accent transition-colors',
                            index < displayedJoinedCommunities.length - 1 ? 'border-b border-border' : ''
                        ]">
                            <!-- 社区头像 -->
                            <div
                                class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 mr-3">
                                <span class="text-sm font-bold text-primary">
                                    {{ community.name.charAt(0).toUpperCase() }}
                                </span>
                            </div>

                            <!-- 社区信息 -->
                            <div class="min-w-0 flex-1">
                                <router-link :to="`/g/${community.name}`"
                                    class="font-medium text-foreground hover:text-primary transition-colors truncate block">
                                    g/{{ community.name }}
                                </router-link>
                                <p class="text-sm text-muted-foreground truncate">
                                    {{ community.display_name }}
                                </p>
                            </div>

                            <!-- 统计信息 -->
                            <div class="flex items-center space-x-4 text-xs text-muted-foreground ml-4">
                                <span class="flex items-center whitespace-nowrap">
                                    <Users class="w-3 h-3 mr-1" />
                                    {{ formatNumber(community.member_count || 0) }}
                                </span>
                                <span class="hidden sm:block whitespace-nowrap">{{ formatNumber(community.post_count ||
                                    0) }}
                                    帖子</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { Users } from 'lucide-vue-next'
import type { Community } from '@/types/entities'

interface Props {
    ownedCommunities: Community[]
    joinedCommunities: Community[]
    displayedOwnedCommunities: Community[]
    displayedJoinedCommunities: Community[]
    showAllOwned: boolean
    showAllJoined: boolean
    formatNumber: (num: number) => string
}

defineProps<Props>()

defineEmits<{
    toggleOwnedExpanded: []
    toggleJoinedExpanded: []
}>()
</script>