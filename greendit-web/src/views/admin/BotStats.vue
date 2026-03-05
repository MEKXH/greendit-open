<template>
  <div>
    <h1 class="text-2xl font-bold text-foreground mb-6">机器人统计</h1>

    <!-- 加载状态 -->
    <div v-if="loading" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <Card v-for="i in 4" :key="i">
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
    <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <Card v-for="item in statCards" :key="item.label">
        <CardHeader class="flex flex-row items-center justify-between pb-2">
          <CardDescription>{{ item.label }}</CardDescription>
          <component :is="item.icon" class="w-4 h-4 text-muted-foreground" />
        </CardHeader>
        <CardContent>
          <div class="text-2xl font-bold text-foreground">{{ item.value }}</div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { Phone, Coins, Clock, Bot } from 'lucide-vue-next'
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { getBotStats, type BotStats } from '@/api/admin'

const stats = ref<BotStats | null>(null)
const loading = ref(false)
const error = ref('')

const statCards = computed(() => {
  if (!stats.value) return []
  return [
    {
      label: '总调用次数',
      value: stats.value.total_calls.toLocaleString(),
      icon: Phone,
    },
    {
      label: '总消耗Token',
      value: stats.value.total_tokens.toLocaleString(),
      icon: Coins,
    },
    {
      label: '平均响应时间',
      value: `${stats.value.avg_response_time.toFixed(0)} ms`,
      icon: Clock,
    },
    {
      label: '活跃机器人',
      value: stats.value.active_bots.toLocaleString(),
      icon: Bot,
    },
  ]
})

async function fetchStats() {
  loading.value = true
  error.value = ''
  try {
    stats.value = await getBotStats()
  } catch (e: any) {
    error.value = e.message || '获取机器人统计失败'
  } finally {
    loading.value = false
  }
}

onMounted(fetchStats)
</script>
