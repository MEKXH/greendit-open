<template>
  <aside
    class="w-full bg-sidebar h-full flex flex-col lg:border-r lg:border-sidebar-border lg:rounded-none rounded-r-2xl min-h-0">
    <div class="p-3 sm:p-4 flex-1 overflow-y-auto scrollbar-hide">
      <!-- Mobile Close Button -->
      <div class="lg:hidden flex items-center justify-between mb-4 pb-2 border-b border-sidebar-border">
        <h2 class="text-lg font-semibold text-sidebar-foreground">菜单</h2>
        <Button variant="ghost" size="sm" class="p-2 -mr-2" @click="$emit('close')" aria-label="关闭菜单">
          <X class="w-5 h-5" />
        </Button>
      </div>
      <nav class="space-y-0.5">
        <router-link v-for="item in navigation" :key="item.name" :to="item.to"
          class="flex items-center justify-between px-3 py-3 lg:py-2.5 rounded-lg text-sm font-medium transition-all duration-200 touch-manipulation relative"
          :class="isActive(item.to)
            ? 'bg-accent text-accent-foreground'
            : 'text-muted-foreground hover:bg-accent/50 hover:text-accent-foreground active:bg-accent/70'"
          @click="handleNavClick">
          <div class="flex items-center">
            <!-- 选中状态指示器 -->
            <div v-if="isActive(item.to)" class="absolute left-4 w-1.5 h-1.5 bg-primary rounded-full"></div>
            <component :is="item.icon" class="w-5 h-5 ml-4 mr-3 shrink-0"
              :class="isActive(item.to) ? 'text-primary' : ''" />
            {{ item.name }}
          </div>
          <div v-if="item.badge && item.badge > 0"
            class="bg-destructive text-destructive-foreground text-xs rounded-full min-w-4.5 h-4.5 flex items-center justify-center px-1 font-medium">
            {{ item.badge > 99 ? '99+' : item.badge }}
          </div>
        </router-link>
      </nav>

      <!-- 分割线 -->
      <div class="border-t border-sidebar-border my-4"></div>

      <div class="mt-6 lg:mt-8">
        <h3 class="px-3 text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
          我的社区
        </h3>
        <div class="space-y-0.5">
          <router-link v-for="community in subscribedCommunities" :key="community.id" :to="`/g/${community.name}`"
            class="flex items-center px-3 py-3 lg:py-2.5 rounded-lg text-sm transition-all duration-200 text-muted-foreground hover:bg-accent/50 hover:text-accent-foreground active:bg-accent/70 touch-manipulation relative"
            :class="isActive(`/g/${community.name}`) ? 'bg-accent text-accent-foreground' : ''" @click="handleNavClick">
            <!-- 选中状态指示器 -->
            <div v-if="isActive(`/g/${community.name}`)" class="absolute left-4 w-1.5 h-1.5 bg-primary rounded-full">
            </div>
            <Avatar class="w-6 h-6 ml-4 mr-3 shrink-0">
              <AvatarImage :src="''" :alt="community.name" />
              <AvatarFallback class="bg-muted text-muted-foreground text-xs font-bold">
                {{ community.name.charAt(0).toUpperCase() }}
              </AvatarFallback>
            </Avatar>
            <span class="truncate">g/{{ community.name }}</span>
          </router-link>

          <Button as-child variant="ghost"
            class="justify-start h-auto px-3 py-3 lg:py-2.5 text-muted-foreground hover:bg-accent/50 hover:text-accent-foreground active:bg-accent/70 w-full touch-manipulation transition-all duration-200"
            @click="handleNavClick">
            <router-link to="/create-community" class="flex items-center w-full">
              <Plus class="w-5 h-5 ml-4 mr-3 shrink-0" />
              创建社区
            </router-link>
          </Button>
        </div>
      </div>

      <!-- 分割线 -->
      <div class="border-t border-sidebar-border my-4"></div>

      <div class="mt-6 lg:mt-8">
        <h3 class="px-3 text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
          资源
        </h3>
        <div class="space-y-0.5">
          <router-link v-for="resource in resources" :key="resource.name" :to="resource.href"
            class="flex items-center px-3 py-3 lg:py-2.5 rounded-lg text-sm transition-all duration-200 text-muted-foreground hover:bg-accent/50 hover:text-accent-foreground active:bg-accent/70 touch-manipulation relative"
            :class="isActive(resource.href) ? 'bg-accent text-accent-foreground' : ''" @click="handleNavClick">
            <!-- 选中状态指示器 -->
            <div v-if="isActive(resource.href)" class="absolute left-4 w-1.5 h-1.5 bg-primary rounded-full"></div>
            <component :is="resource.icon" class="w-5 h-5 ml-4 mr-3 shrink-0"
              :class="isActive(resource.href) ? 'text-primary' : ''" />
            {{ resource.name }}
          </router-link>
        </div>
      </div>
    </div>

    <!-- 主题切换 - 固定在底部 -->
    <div
      class="p-3 sm:p-4 pb-[calc(0.75rem+env(safe-area-inset-bottom))] lg:pb-3 sm:lg:pb-4 border-t border-sidebar-border mt-auto shrink-0">
      <div class="flex items-center justify-center gap-1 p-1 bg-muted rounded-lg transition-all duration-300">
        <Button variant="ghost" size="sm" :class="[
          'flex-1 h-8 px-2 rounded-md transition-all duration-300 ease-in-out transform',
          themeStore.theme === 'light'
            ? 'bg-background text-foreground shadow-sm scale-105'
            : 'text-muted-foreground hover:text-foreground hover:scale-102'
        ]" @click="setThemeWithAnimation('light')" aria-label="切换到浅色模式" title="浅色模式"
          :aria-pressed="themeStore.theme === 'light'">
          <Sun class="w-4 h-4 transition-transform duration-200"
            :class="themeStore.theme === 'light' ? 'scale-110' : ''" />
        </Button>
        <Button variant="ghost" size="sm" :class="[
          'flex-1 h-8 px-2 rounded-md transition-all duration-300 ease-in-out transform',
          themeStore.theme === 'dark'
            ? 'bg-background text-foreground shadow-sm scale-105'
            : 'text-muted-foreground hover:text-foreground hover:scale-102'
        ]" @click="setThemeWithAnimation('dark')" aria-label="切换到深色模式" title="深色模式"
          :aria-pressed="themeStore.theme === 'dark'">
          <Moon class="w-4 h-4 transition-transform duration-200"
            :class="themeStore.theme === 'dark' ? 'scale-110' : ''" />
        </Button>
        <Button variant="ghost" size="sm" :class="[
          'flex-1 h-8 px-2 rounded-md transition-all duration-300 ease-in-out transform',
          themeStore.theme === 'auto'
            ? 'bg-background text-foreground shadow-sm scale-105'
            : 'text-muted-foreground hover:text-foreground hover:scale-102'
        ]" @click="setThemeWithAnimation('auto')" aria-label="跟随系统主题" title="跟随系统"
          :aria-pressed="themeStore.theme === 'auto'">
          <Monitor class="w-4 h-4 transition-transform duration-200"
            :class="themeStore.theme === 'auto' ? 'scale-110' : ''" />
        </Button>
      </div>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  Home,
  TrendingUp,
  Clock,
  Star,
  Users,
  Plus,
  BookOpen,
  HelpCircle,
  Shield,
  X,
  MessageCircle,
  Bell,
  Sun,
  Moon,
  Monitor,
  Tag
} from 'lucide-vue-next'
import type { LucideIcon } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { useAuthStore } from '@/stores/auth'
import { useCommunityStore } from '@/stores/community'
import { useNotificationStore } from '@/stores/notification'
import { useThemeStore } from '@/stores/theme'

const route = useRoute()
const authStore = useAuthStore()
const communityStore = useCommunityStore()
const notificationStore = useNotificationStore()
const themeStore = useThemeStore()

defineEmits(['close'])

interface NavigationItem {
  name: string
  to: string
  icon: LucideIcon
  badge?: number
}

interface ResourceItem {
  name: string
  href: string
  icon: LucideIcon
}

const navigation = computed<NavigationItem[]>(() => {
  const baseNavigation: NavigationItem[] = [
    { name: '首页', to: '/', icon: Home },
    { name: '热门', to: '/hot', icon: TrendingUp },
    { name: '最新', to: '/new', icon: Clock },
  ]

  // 只有登录用户才显示这些菜单
  if (authStore.isAuthenticated) {
    baseNavigation.push(
      { name: '通知', to: '/notifications', icon: Bell, badge: notificationStore.unreadCount },
      { name: '消息', to: '/messages', icon: MessageCircle },
      { name: '收藏', to: '/saved', icon: Star }
    )
  }

  baseNavigation.push({ name: '社区', to: '/communities', icon: Users })
  baseNavigation.push({ name: '标签', to: '/tags', icon: Tag })

  return baseNavigation
})

const resources: ResourceItem[] = [
  { name: '服务条款', href: '/terms', icon: BookOpen },
  { name: '社区准则', href: '/community-guidelines', icon: Shield },
  { name: '帮助中心', href: '/help', icon: HelpCircle },
]

const subscribedCommunities = computed(() => {
  return communityStore.subscribedCommunities
})

const isActive = (path: string) => {
  return route.path === path
}

const handleNavClick = () => {
  // Close mobile sidebar when navigation item is clicked
  if (window.innerWidth < 1024) {
    // Small delay to allow navigation to complete
    setTimeout(() => {
      document.dispatchEvent(new CustomEvent('close-mobile-sidebar'))
    }, 100)
  }
}

const setThemeWithAnimation = (theme: 'light' | 'dark' | 'auto') => {
  // Add a moderate delay to allow smooth transition without feeling laggy
  setTimeout(() => {
    themeStore.setTheme(theme)
  }, 80)
}

// 组件挂载时加载订阅社区
onMounted(async () => {
  if (authStore.isAuthenticated) {
    await communityStore.fetchSubscribedCommunities()
  }
})

// 监听认证状态变化，当用户登录时加载订阅社区
watch(() => authStore.isAuthenticated, async (isAuthenticated) => {
  if (isAuthenticated) {
    await communityStore.fetchSubscribedCommunities()
  } else {
    // 用户登出时清空订阅社区列表
    communityStore.subscribedCommunities = []
  }
})
</script>