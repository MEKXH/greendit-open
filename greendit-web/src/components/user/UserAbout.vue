<template>
    <div class="p-3 sm:p-4 md:p-6">
        <div class="space-y-3 md:space-y-4">
            <!-- 基本信息 -->
            <div class="flex flex-col bg-card rounded-lg border border-border p-3 md:p-4">
                <div class="space-y-2 md:space-y-3 flex flex-col">
                    <!-- 个人简介 -->
                    <div v-if="userProfile.bio || isOwnProfile" class="pb-2 md:pb-3 border-b border-border">
                        <div class="flex items-center justify-between mb-1 md:mb-2">
                            <span class="text-muted-foreground text-sm">个人简介</span>
                        </div>
                        <p class="text-foreground text-sm leading-relaxed">
                            {{ userProfile.bio || '还没有添加个人简介' }}
                        </p>
                    </div>

                    <!-- 其他信息 -->
                    <div class="grid grid-cols-1 md:grid-cols-2 gap-y-1.5 md:gap-y-2 gap-x-4 md:gap-x-6 text-sm">
                        <!-- 真实姓名 -->
                        <div v-if="shouldShowField('fullName')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <User class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">姓名</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ userProfile.fullName || '未设置'
                                }}</span>
                                <Eye v-if="isPrivateField('fullName')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 邮箱 -->
                        <div v-if="shouldShowField('email')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <Mail class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">邮箱</span>
                            </div>
                            <div class="flex items-center min-w-0 flex-1 justify-end">
                                <span class="text-foreground truncate text-right">{{
                                    userProfile.email || '未设置' }}</span>
                                <Eye v-if="isPrivateField('email')" class="w-3 h-3 ml-1 text-gray-400 shrink-0" />
                            </div>
                        </div>

                        <!-- 年龄 -->
                        <div v-if="shouldShowField('age')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <User class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">年龄</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ userProfile.age || '未设置' }}</span>
                                <Eye v-if="isPrivateField('age')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 生日 -->
                        <div v-if="shouldShowField('birthday')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <Calendar class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">生日</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ formatBirthday(userProfile.birthday)
                                }}</span>
                                <Eye v-if="isPrivateField('birthday')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 性别 -->
                        <div v-if="shouldShowField('gender')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <User class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">性别</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ formatGender(userProfile.gender)
                                }}</span>
                                <Eye v-if="isPrivateField('gender')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 位置 -->
                        <div v-if="shouldShowField('address')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <MapPin class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">位置</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ userProfile.address || '未设置'
                                }}</span>
                                <Eye v-if="isPrivateField('address')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 职业 -->
                        <div v-if="shouldShowField('occupation')" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <Briefcase class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">职业</span>
                            </div>
                            <div class="flex items-center">
                                <span class="text-foreground">{{ userProfile.occupation || '未设置'
                                }}</span>
                                <Eye v-if="isPrivateField('occupation')" class="w-3 h-3 ml-1 text-gray-400" />
                            </div>
                        </div>

                        <!-- 网站 -->
                        <div v-if="userProfile.website" class="flex items-center justify-between">
                            <div class="flex items-center">
                                <Globe class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">网站</span>
                            </div>
                            <a :href="userProfile.website" target="_blank" rel="noopener noreferrer"
                                class="text-primary hover:text-green-700 dark:hover:text-green-300 transition-colors truncate text-right min-w-0 flex-1">
                                {{ userProfile.website.replace(/^https?:\/\//, '') }}
                            </a>
                        </div>

                        <!-- 加入时间 -->
                        <div class="flex items-center justify-between">
                            <div class="flex items-center">
                                <CalendarIcon class="w-3 h-3 mr-2 text-gray-400" />
                                <span class="text-muted-foreground">加入时间</span>
                            </div>
                            <span class="text-foreground">{{ formatDate(userProfile.created_at || '')
                            }}</span>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 活动统计 -->
            <div class="flex flex-col bg-card rounded-lg border border-border p-3 md:p-4">
                <h4 class="font-medium mb-2 md:mb-3 text-foreground">活动统计</h4>
                <div class="grid grid-cols-2 md:grid-cols-4 gap-2 md:gap-4 text-center">
                    <div class="p-2 md:p-3">
                        <div class="text-base md:text-lg font-semibold text-primary">
                            {{ userStats.postCount }}
                        </div>
                        <div class="text-xs text-muted-foreground">帖子</div>
                    </div>
                    <div class="p-2 md:p-3">
                        <div class="text-base md:text-lg font-semibold text-blue-600 dark:text-blue-400">
                            {{ userStats.commentCount }}
                        </div>
                        <div class="text-xs text-muted-foreground">评论</div>
                    </div>
                    <div class="p-2 md:p-3">
                        <div class="text-base md:text-lg font-semibold text-orange-600 dark:text-orange-400">
                            {{ userStats.karma }}
                        </div>
                        <div class="text-xs text-muted-foreground">声望</div>
                    </div>
                    <div class="p-2 md:p-3">
                        <div class="text-base md:text-lg font-semibold text-purple-600 dark:text-purple-400">
                            {{ (joinedCommunities.length) + (ownedCommunities.length) }}
                        </div>
                        <div class="text-xs text-muted-foreground">社区</div>
                    </div>
                </div>
            </div>

            <!-- 兴趣爱好 -->
            <div v-if="shouldShowField('interests') && userProfile.interests?.length"
                class="flex flex-col bg-card rounded-lg border border-border p-3 md:p-4">
                <h4 class="font-medium mb-2 md:mb-3 text-foreground flex items-center">
                    <Heart class="w-4 h-4 mr-2 text-gray-400" />
                    兴趣爱好
                    <Eye v-if="isPrivateField('interests')" class="w-3 h-3 ml-2 text-gray-400" />
                </h4>
                <div class="flex flex-wrap gap-1.5">
                    <Badge v-for="interest in userProfile.interests" :key="interest" variant="secondary"
                        class="text-xs py-1 px-2">
                        {{ interest }}
                    </Badge>
                </div>
            </div>

            <!-- 隐私提示（仅本人可见） -->
            <div v-if="isOwnProfile && hasPrivateFields" class="bg-blue-50 dark:bg-blue-950/20 rounded-lg p-3">
                <div class="flex items-center text-sm">
                    <Eye class="w-4 h-4 text-blue-500 mr-2 shrink-0" />
                    <span class="text-blue-700 dark:text-blue-300">
                        带有
                        <Eye class="w-3 h-3 inline mx-1" /> 的信息仅您可见
                    </span>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { Eye, Mail, MapPin, Calendar, Briefcase, Globe, Heart, User, Calendar as CalendarIcon } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import type { User as UserType, Community } from '@/types/entities'

interface Props {
    userProfile: UserType
    userStats: {
        postCount: number
        commentCount: number
        karma: number
    }
    isOwnProfile: boolean
    joinedCommunities: Community[]
    ownedCommunities: Community[]
    shouldShowField: (field: string) => boolean
    isPrivateField: (field: string) => boolean
    hasPrivateFields: boolean
    formatBirthday: (birthday?: string) => string
    formatGender: (gender?: string) => string
    formatDate: (date: string) => string
}

defineProps<Props>()
</script>