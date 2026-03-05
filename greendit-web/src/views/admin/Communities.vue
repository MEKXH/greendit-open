<template>
  <div>
    <h1 class="text-2xl font-bold text-foreground mb-6">社区管理</h1>

    <!-- 加载状态 -->
    <div v-if="loading" class="space-y-3">
      <div v-for="i in 5" :key="i" class="h-12 bg-muted animate-pulse rounded" />
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="text-center py-12">
      <p class="text-destructive mb-4">{{ error }}</p>
      <Button variant="outline" @click="fetchCommunities">重试</Button>
    </div>

    <!-- 社区表格 -->
    <div v-else>
      <div class="rounded-md border overflow-x-auto">
        <table class="w-full text-sm">
          <thead>
            <tr class="border-b bg-muted/50">
              <th class="text-left p-3 font-medium text-muted-foreground">名称</th>
              <th class="text-left p-3 font-medium text-muted-foreground">标题</th>
              <th class="text-right p-3 font-medium text-muted-foreground">订阅者</th>
              <th class="text-right p-3 font-medium text-muted-foreground">帖子数</th>
              <th class="text-left p-3 font-medium text-muted-foreground">创建时间</th>
              <th class="text-center p-3 font-medium text-muted-foreground">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="community in communities" :key="community.id"
              class="border-b last:border-0 hover:bg-muted/30 transition-colors">
              <td class="p-3 font-medium text-foreground">g/{{ community.name }}</td>
              <td class="p-3 text-muted-foreground">{{ community.title }}</td>
              <td class="p-3 text-right text-foreground">
                {{ community.subscribers.toLocaleString() }}
              </td>
              <td class="p-3 text-right text-foreground">
                {{ community.post_count.toLocaleString() }}
              </td>
              <td class="p-3 text-muted-foreground">
                {{ formatDate(community.created_at) }}
              </td>
              <td class="p-3 text-center">
                <Badge v-if="community.is_archived" variant="secondary">已归档</Badge>
                <Badge v-else-if="community.is_private" variant="outline">私有</Badge>
                <Badge v-else variant="default">公开</Badge>
              </td>
            </tr>
            <tr v-if="communities.length === 0">
              <td colspan="6" class="p-8 text-center text-muted-foreground">暂无社区数据</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 分页 -->
      <div v-if="totalPages > 1" class="flex items-center justify-center gap-2 mt-4">
        <Button variant="outline" size="sm" :disabled="page <= 1" @click="goToPage(page - 1)">
          上一页
        </Button>
        <span class="text-sm text-muted-foreground">
          第 {{ page }} / {{ totalPages }} 页
        </span>
        <Button variant="outline" size="sm" :disabled="page >= totalPages" @click="goToPage(page + 1)">
          下一页
        </Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { getAdminCommunities } from '@/api/admin'
import type { CommunityDTO } from '@/types/api'

const communities = ref<CommunityDTO[]>([])
const loading = ref(false)
const error = ref('')
const page = ref(1)
const totalPages = ref(1)
const pageSize = 20

function formatDate(dateStr: string): string {
  return new Date(dateStr).toLocaleDateString('zh-CN')
}

async function fetchCommunities() {
  loading.value = true
  error.value = ''
  try {
    const res = await getAdminCommunities({ page: page.value, page_size: pageSize })
    communities.value = res.data ?? []
    if (res.pagination) {
      totalPages.value = res.pagination.total_pages
    }
  } catch (e: any) {
    error.value = e.message || '获取社区列表失败'
  } finally {
    loading.value = false
  }
}

function goToPage(p: number) {
  page.value = p
  fetchCommunities()
}

onMounted(fetchCommunities)
</script>
