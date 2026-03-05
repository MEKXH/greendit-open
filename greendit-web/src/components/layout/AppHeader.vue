<template>
  <header ref="headerRef" class="fixed top-0 left-0 z-40 bg-background border-b border-border"
    style="right: 0; width: 100vw;">
    <div class="w-full px-3 sm:px-4">
      <div class="flex items-center justify-between h-14 sm:h-16">
        <div class="flex items-center space-x-2 sm:space-x-3 min-w-0">
          <!-- Mobile Hamburger Menu -->
          <Button variant="ghost" size="sm" aria-label="切换侧边栏"
            class="lg:hidden p-1.5 shrink-0 rounded-lg hover:bg-green-50 dark:hover:bg-green-900  active:bg-green-100 dark:active:bg-green-900 dark:active:bg-opacity-30 transition-all duration-200 hover:scale-105 active:scale-95"
            @click="toggleSidebar">
            <Menu :class="[
              'w-5 h-5 transition-all duration-300 ease-in-out',
              props.sidebarOpen ? 'rotate-90 scale-110' : 'rotate-0 scale-100'
            ]" />
          </Button>

          <router-link to="/"
            class="text-lg sm:text-xl md:text-2xl font-bold text-primary hover:text-green-700 dark:hover:text-green-300 transition-colors truncate">
            Greendit
          </router-link>
        </div>

        <!-- Desktop Search Bar -->
        <div class="hidden sm:flex flex-1 max-w-xl mx-4 lg:mx-8">
          <div class="relative w-full">
            <Input ref="desktopSearchInput" v-model="searchQuery" type="text" placeholder="搜索帖子、用户..." aria-label="全站搜索"
              class="pl-10 pr-4 bg-input border-gray-200 dark:border-input text-foreground placeholder:text-muted-foreground rounded-full focus-visible:ring-green-500 focus-visible:border-green-500"
              @keydown.enter="handleSearch" @focus="isSearchFocused = true" @blur="isSearchFocused = false" />
            <Search class="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground w-4 h-4" />
            <div v-if="!isSearchFocused && !searchQuery"
              class="absolute right-3 top-1/2 transform -translate-y-1/2 pointer-events-none hidden md:flex items-center gap-1">
              <kbd
                class="pointer-events-none inline-flex h-5 select-none items-center gap-1 rounded border bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground opacity-100">
                <span class="text-xs">{{ shortcutLabel }}</span>
              </kbd>
            </div>
          </div>
        </div>

        <nav class="flex items-center space-x-0.5 sm:space-x-1 shrink-0 mr-2 sm:mr-4">
          <!-- Mobile Search Button -->
          <Button variant="ghost" size="sm" class="sm:hidden p-1.5 shrink-0" @click="toggleMobileSearch"
            aria-label="打开搜索栏">
            <Search class="w-4 h-4" />
          </Button>
          <template v-if="user">
            <!-- Create Post Button -->
            <Tooltip>
              <TooltipTrigger as-child>
                <Button variant="ghost" size="sm" class="p-1.5 sm:p-2" as-child>
                  <router-link to="/create-post" aria-label="创建新帖子">
                    <Plus class="w-4 sm:w-5 h-4 sm:h-5 text-primary" />
                  </router-link>
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                <p>创建新帖子</p>
              </TooltipContent>
            </Tooltip>

            <!-- Notification Icons -->
            <Tooltip>
              <TooltipTrigger as-child>
                <Button variant="ghost" size="sm" class="p-1.5 sm:p-2 relative" as-child>
                  <router-link to="/notifications" aria-label="通知中心">
                    <Bell class="w-4 sm:w-5 h-4 sm:h-5 text-muted-foreground" />
                    <span v-if="unreadNotificationCount > 0"
                      class="absolute -top-1 -right-1 bg-red-500 text-white text-xs rounded-full min-w-4.5 h-4.5 flex items-center justify-center px-1 font-medium">
                      {{ unreadNotificationCount > 99 ? '99+' : unreadNotificationCount }}
                    </span>
                  </router-link>
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                <p>通知中心</p>
              </TooltipContent>
            </Tooltip>

            <Tooltip>
              <TooltipTrigger as-child>
                <Button variant="ghost" size="sm" class="p-1.5 sm:p-2" as-child>
                  <router-link to="/messages" aria-label="私信">
                    <MessageCircle class="w-4 sm:w-5 h-4 sm:h-5 text-muted-foreground" />
                  </router-link>
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                <p>私信</p>
              </TooltipContent>
            </Tooltip>

            <DropdownMenu>
              <DropdownMenuTrigger as-child>
                <Button variant="ghost" class="flex items-center space-x-1 px-1 sm:px-2 py-1.5" aria-label="用户菜单">
                  <Avatar class="w-7 sm:w-8 h-7 sm:h-8 ml-2 sm:ml-0">
                    <AvatarImage :src="user.avatar || ''" :alt="user.username" />
                    <AvatarFallback
                      class="bg-green-100 dark:bg-green-900 dark:bg-opacity-30 text-primary text-xs sm:text-sm">
                      {{ user.username.charAt(0).toUpperCase() }}
                    </AvatarFallback>
                  </Avatar>
                  <span
                    class="hidden sm:block text-sm font-medium text-muted-foreground max-w-16 sm:max-w-20 md:max-w-none truncate">{{
                      user.username }}</span>
                  <ChevronDown class="w-3 sm:w-4 h-3 sm:h-4 text-muted-foreground" />
                </Button>
              </DropdownMenuTrigger>

              <DropdownMenuContent align="end" class="w-48">
                <DropdownMenuItem as-child>
                  <router-link :to="`/user/${user.username}`" class="flex w-full">
                    我的主页
                  </router-link>
                </DropdownMenuItem>
                <DropdownMenuItem as-child>
                  <router-link to="/settings" class="flex w-full">
                    设置
                  </router-link>
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem @click="logout" class="text-red-600 focus:text-red-600">
                  退出登录
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </template>

          <template v-else>
            <Button variant="ghost" size="sm" class="text-xs sm:text-sm px-2 py-1.5" as-child>
              <router-link to="/login">
                登录
              </router-link>
            </Button>
            <Button size="sm"
              class="text-xs sm:text-sm px-2 py-1.5 bg-primary hover:bg-primary/90 text-primary-foreground" as-child>
              <router-link to="/register">
                注册
              </router-link>
            </Button>
          </template>
        </nav>
      </div>

      <!-- Mobile Search Bar -->
      <Transition name="search">
        <div v-if="showMobileSearch" class="sm:hidden px-3 pb-3">
          <div class="relative">
            <Input ref="mobileSearchInput" type="text" placeholder="搜索帖子、用户..." aria-label="全站搜索"
              class="pl-10 pr-4 bg-input border-gray-200 dark:border-input text-foreground placeholder:text-muted-foreground rounded-full focus-visible:ring-green-500 focus-visible:border-green-500 h-10"
              @keydown.enter="handleMobileSearch" @blur="hideMobileSearch" />
            <Search class="absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground w-4 h-4" />
          </div>
        </div>
      </Transition>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search, Bell, MessageCircle, ChevronDown, Menu, Plus } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notification'

const props = defineProps<{
  sidebarOpen?: boolean
}>()

const emit = defineEmits(['toggle-sidebar'])

const router = useRouter()
const authStore = useAuthStore()
const notificationStore = useNotificationStore()
const showMobileSearch = ref(false)
const mobileSearchInput = ref<HTMLInputElement>()
const desktopSearchInput = ref<any>(null)
const searchQuery = ref('')
const isSearchFocused = ref(false)
const shortcutLabel = ref('Ctrl K')

const user = authStore.user
const unreadNotificationCount = computed(() => notificationStore.unreadCount)

// AppHeader 不再需要初始化通知系统，统一在 App.vue 中处理

const handleKeydown = (e: KeyboardEvent) => {
  if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
    e.preventDefault()
    if (desktopSearchInput.value && desktopSearchInput.value.$el) {
      desktopSearchInput.value.$el.focus()
    }
  }
}

onMounted(() => {
  if (typeof navigator !== 'undefined' && navigator.platform.toUpperCase().indexOf('MAC') >= 0) {
    shortcutLabel.value = '⌘K'
  } else {
    shortcutLabel.value = 'Ctrl K'
  }
  window.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeydown)
})

const handleSearch = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.value.trim()) {
    router.push({ name: 'search', query: { q: target.value.trim() } })
  }
}

const handleMobileSearch = (event: Event) => {
  handleSearch(event)
  showMobileSearch.value = false
}

const toggleMobileSearch = async () => {
  showMobileSearch.value = !showMobileSearch.value
  if (showMobileSearch.value) {
    await nextTick()
    mobileSearchInput.value?.focus()
  }
}

const hideMobileSearch = () => {
  setTimeout(() => {
    showMobileSearch.value = false
  }, 150)
}

const toggleSidebar = () => {
  emit('toggle-sidebar')
}

const logout = () => {
  authStore.logout()
  router.push('/').then(() => {
    // 刷新页面以确保所有状态都被清除
    window.location.reload()
  })
}
</script>

<style scoped>
.search-enter-active,
.search-leave-active {
  transition: all 0.3s ease;
}

.search-enter-from,
.search-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}
</style>
