<template>
  <div class="min-h-screen bg-background flex">
    <!-- 侧边栏 -->
    <aside class="fixed left-0 top-0 h-screen w-56 bg-card border-r flex flex-col z-30">
      <!-- Logo -->
      <div class="h-14 flex items-center gap-2 px-4 border-b">
        <div class="w-8 h-8 bg-green-600 rounded-lg flex items-center justify-center">
          <Shield class="w-5 h-5 text-white" />
        </div>
        <span class="font-bold text-foreground">管理后台</span>
      </div>

      <!-- 导航链接 -->
      <nav class="flex-1 p-3 space-y-1">
        <RouterLink v-for="item in navItems" :key="item.name" :to="item.to" :class="[
          'flex items-center gap-3 px-3 py-2 rounded-md text-sm transition-colors',
          isActive(item.name)
            ? 'bg-primary text-primary-foreground'
            : 'text-muted-foreground hover:bg-accent hover:text-foreground',
        ]">
          <component :is="item.icon" class="w-4 h-4" />
          {{ item.label }}
        </RouterLink>
      </nav>

      <!-- 底部返回链接 -->
      <div class="p-3 border-t">
        <RouterLink to="/"
          class="flex items-center gap-3 px-3 py-2 rounded-md text-sm text-muted-foreground hover:bg-accent hover:text-foreground transition-colors">
          <ArrowLeft class="w-4 h-4" />
          返回首页
        </RouterLink>
      </div>
    </aside>

    <!-- 主内容区 -->
    <main class="flex-1 ml-56">
      <div class="p-6 max-w-6xl mx-auto">
        <router-view />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard,
  Users,
  Megaphone,
  Bot,
  Shield,
  ArrowLeft,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

// 非管理员重定向
if (!authStore.isAdmin) {
  router.replace({ name: 'home' })
}

const navItems = [
  { name: 'admin-dashboard', to: '/admin', label: '仪表盘', icon: LayoutDashboard },
  { name: 'admin-communities', to: '/admin/communities', label: '社区管理', icon: Users },
  { name: 'admin-broadcast', to: '/admin/broadcast', label: '系统广播', icon: Megaphone },
  { name: 'admin-bot-stats', to: '/admin/bot-stats', label: '机器人统计', icon: Bot },
]

const isActive = computed(() => (name: string) => route.name === name)
</script>
