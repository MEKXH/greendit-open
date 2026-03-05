<template>
  <div class="flex flex-col divide-y divide-sidebar-border">
    <!-- 社区简介卡片 -->
    <div v-if="currentCommunity" class="py-6 first:pt-0 last:pb-0">
      <div class="px-2">
        <div class="flex items-center gap-2 mb-3">
          <div class="w-2 h-2 bg-green-500 rounded-full"></div>
          <h3 class="font-semibold text-foreground">关于社区</h3>
        </div>
        <div class="space-y-3">
          <p class="text-sm text-muted-foreground leading-relaxed">
            {{ currentCommunity.description }}
          </p>
          <div class="pt-2 border-t space-y-2">
            <div class="flex items-center justify-between text-sm">
              <span class="text-muted-foreground flex items-center gap-1.5">
                <Users class="w-3.5 h-3.5" />
                成员
              </span>
              <span class="font-medium">{{ formatNumber(currentCommunity.subscribers || 0) }}</span>
            </div>
            <div class="flex items-center justify-between text-sm">
              <span class="text-muted-foreground flex items-center gap-1.5">
                <FileText class="w-3.5 h-3.5" />
                帖子
              </span>
              <span class="font-medium">{{ formatNumber(currentCommunity.post_count || 0) }}</span>
            </div>
            <div class="flex items-center justify-between text-sm">
              <span class="text-muted-foreground flex items-center gap-1.5">
                <Calendar class="w-3.5 h-3.5" />
                创建于
              </span>
              <span class="font-medium">{{ formatDate(currentCommunity.created_at) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 社区规则卡片 -->
    <div v-if="rulesArray.length > 0" class="py-6 first:pt-0 last:pb-0">
      <div class="px-2">
        <div class="flex items-center gap-2 mb-3">
          <div class="w-2 h-2 bg-orange-500 rounded-full"></div>
          <h3 class="font-semibold text-foreground">社区规则</h3>
        </div>
        <ol class="space-y-2">
          <li v-for="(rule, index) in rulesArray" :key="index" class="flex text-sm">
            <span class="text-muted-foreground mr-2 shrink-0 font-medium">{{ index + 1 }}.</span>
            <span class="text-foreground/80 leading-relaxed">{{ rule }}</span>
          </li>
        </ol>
      </div>
    </div>

    <!-- 社区公告/指南卡片 -->
    <div v-if="guidelinesArray.length > 0" class="py-6 first:pt-0 last:pb-0">
      <div class="px-2">
        <div class="flex items-center gap-2 mb-3">
          <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
          <h3 class="font-semibold text-foreground">社区公告</h3>
        </div>
        <div class="space-y-2">
          <div v-for="(guideline, index) in guidelinesArray" :key="index"
            class="text-sm text-foreground/80 leading-relaxed pl-2 border-l-2 border-blue-500/30">
            {{ guideline }}
          </div>
        </div>
      </div>
    </div>

    <!-- 版主信息卡片（如果有创建者信息） -->
    <div v-if="currentCommunity?.creator" class="py-6 first:pt-0 last:pb-0">
      <div class="px-2">
        <div class="flex items-center gap-2 mb-3">
          <div class="w-2 h-2 bg-purple-500 rounded-full"></div>
          <h3 class="font-semibold text-foreground">管理团队</h3>
        </div>
        <div class="space-y-2">
          <router-link :to="`/user/${currentCommunity.creator.username}`"
            class="flex items-center gap-2 p-2 rounded-lg hover:bg-accent/50 transition-colors">
            <div
              class="w-8 h-8 bg-primary/10 text-primary rounded-full flex items-center justify-center text-xs font-bold overflow-hidden">
              <img v-if="currentCommunity.creator.avatar" :src="currentCommunity.creator.avatar"
                :alt="currentCommunity.creator.username" class="w-full h-full object-cover" />
              <span v-else>{{ currentCommunity.creator.username.charAt(0).toUpperCase() }}</span>
            </div>
            <div class="flex-1 min-w-0">
              <div class="text-sm font-medium text-foreground">u/{{ currentCommunity.creator.username }}</div>
              <div class="text-xs text-muted-foreground">创建者</div>
            </div>
          </router-link>
        </div>
      </div>
    </div>

    <!-- 无内容时的占位 -->
    <div v-if="!currentCommunity" class="px-2 py-6 first:pt-0 last:pb-0">
      <div class="flex items-center justify-center py-4">
        <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Users, FileText, Calendar } from 'lucide-vue-next'
import { useCommunityStore } from '@/stores/community'

const communityStore = useCommunityStore()

const currentCommunity = computed(() => communityStore.currentCommunity)

// 将 rules 字符串转换为数组
const rulesArray = computed(() => {
  if (!currentCommunity.value?.rules) return []
  if (typeof currentCommunity.value.rules === 'string') {
    return currentCommunity.value.rules.split('\n').filter(r => r.trim())
  }
  return []
})

// 将 guidelines 字符串转换为数组
const guidelinesArray = computed(() => {
  if (!currentCommunity.value?.guidelines) return []
  if (typeof currentCommunity.value.guidelines === 'string') {
    return currentCommunity.value.guidelines.split('\n').filter(g => g.trim())
  }
  return []
})

const formatNumber = (num: number) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const formatDate = (date: string | undefined) => {
  if (!date) return ''
  return new Date(date).toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'short',
    day: 'numeric'
  })
}
</script>
