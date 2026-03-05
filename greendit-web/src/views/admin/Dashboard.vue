<template>
  <div>
    <h1 class="text-2xl font-bold text-foreground mb-6">仪表盘</h1>

    <!-- 加载状态 -->
    <div v-if="loading" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <Card v-for="i in 6" :key="i">
        <CardHeader class="pb-2">
          <div class="h-4 w-20 bg-muted animate-pulse rounded" />
        </CardHeader>
        <CardContent>
          <div class="h-8 w-24 bg-muted animate-pulse rounded" />
        </CardContent>
      </Card>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="text-center py-12">
      <p class="text-destructive mb-4">{{ error }}</p>
      <Button variant="outline" @click="fetchStats">重试</Button>
    </div>

    <!-- 统计卡片 -->
    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <Card v-for="item in statCards" :key="item.label">
        <CardHeader class="flex flex-row items-center justify-between pb-2">
          <CardDescription>{{ item.label }}</CardDescription>
          <component :is="item.icon" class="w-4 h-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <div class="text-2xl font-bold text-foreground">
            {{ item.value.toLocaleString() }}
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Users, Globe, FileText, MessageSquare, TrendingUp, UserPlus } from 'lucide-vue-next'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { getAdminStats, type AdminStats } from '@/api/admin'

const stats = ref<AdminStats | null>(null)
const loading = ref(false)
const error = ref('')

const statCards = computed(() => {
  if (!stats.value) return []
  return [
    { label: '总用户数', value: stats.value.total_users, icon: Users },
    { label: '总社区数', value: stats.value.total_communities, icon: Globe },
    { label: '总帖子数', value: stats.value.total_posts, icon: FileText },
    { label: '总评论数', value: stats.value.total_comments, icon: MessageSquare },
    { label: '今日新帖', value: stats.value.today_posts, icon: TrendingUp },
    { label: '今日新用户', value: stats.value.today_users, icon: UserPlus },
  ]
})

async function fetchStats() {
  loading.value = true
  error.value = ''
  try {
    stats.value = await getAdminStats()
  } catch (e: any) {
    error.value = e.message || '获取统计数据失败'
  } finally {
    loading.value = false
  }
}

onMounted(fetchStats)
</script>
