<template>
  <div>
    <h1 class="text-2xl font-bold text-foreground mb-6">系统广播</h1>

    <Card class="max-w-2xl">
      <CardHeader>
        <CardTitle>发送广播通知</CardTitle>
        <CardDescription>向所有用户或指定用户发送系统通知</CardDescription>
      </CardHeader>
      <CardContent>
        <form class="space-y-4" @submit.prevent="handleSubmit">
          <!-- 标题 -->
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground">标题</label>
            <Input v-model="form.title" placeholder="通知标题" required />
          </div>

          <!-- 内容 -->
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground">内容</label>
            <Textarea v-model="form.content" placeholder="通知内容" rows="4" required />
          </div>

          <!-- 类型 -->
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground">类型</label>
            <Select v-model="form.type">
              <SelectTrigger>
                <SelectValue placeholder="选择通知类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="system">系统通知</SelectItem>
                <SelectItem value="announcement">公告</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- 优先级 -->
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground">优先级</label>
            <Select v-model="form.priority">
              <SelectTrigger>
                <SelectValue placeholder="选择优先级" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="low">低</SelectItem>
                <SelectItem value="normal">普通</SelectItem>
                <SelectItem value="high">高</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <!-- 指定用户 -->
          <div class="space-y-2">
            <label class="text-sm font-medium text-foreground">
              指定用户ID
              <span class="text-muted-foreground font-normal">（可选，逗号分隔）</span>
            </label>
            <Textarea v-model="form.userIds" placeholder="留空则发送给所有用户，如需指定请输入用户ID，用逗号分隔：1,2,3" rows="2" />
          </div>

          <Button type="submit" :disabled="submitting" class="w-full">
            <Loader2 v-if="submitting" class="w-4 h-4 animate-spin" />
            {{ submitting ? '发送中...' : '发送广播' }}
          </Button>
        </form>
      </CardContent>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { Loader2 } from 'lucide-vue-next'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { broadcastNotification } from '@/api/notification'
import { useToast } from '@/composables/useToast'

const { success, error: showError } = useToast()

const submitting = ref(false)

const form = reactive({
  title: '',
  content: '',
  type: 'system',
  priority: 'normal',
  userIds: '',
})

const priorityMap: Record<string, number> = { low: 0, normal: 1, high: 2 }

async function handleSubmit() {
  if (!form.title.trim() || !form.content.trim()) return

  submitting.value = true
  try {
    const userIds = form.userIds
      .split(',')
      .map((s) => parseInt(s.trim(), 10))
      .filter((n) => !isNaN(n))

    await broadcastNotification({
      title: form.title.trim(),
      content: form.content.trim(),
      type: form.type,
      priority: priorityMap[form.priority] ?? 1,
      user_ids: userIds.length > 0 ? userIds : undefined,
    })

    success('广播发送成功')

    // 重置表单
    form.title = ''
    form.content = ''
    form.type = 'system'
    form.priority = 'normal'
    form.userIds = ''
  } catch (e: any) {
    showError(e.message || '广播发送失败')
  } finally {
    submitting.value = false
  }
}
</script>
