<template>
  <div class="min-h-screen bg-background flex">
    <!-- Skip to content link for accessibility -->
    <a href="#main-content"
      class="fixed top-0 left-0 z-50 px-4 py-3 bg-background text-foreground transition-transform duration-200 -translate-y-full focus:translate-y-0 focus:shadow-md focus:outline-none focus:ring-2 focus:ring-green-500 font-medium">
      跳转到主要内容
    </a>

    <!-- Desktop Left Sidebar - Fixed to left, takes full height -->
    <div v-if="showSidebar && !isMobile" class="fixed left-0 top-0 w-64 h-screen bg-sidebar z-30">
      <div class="h-14 sm:h-16"></div>
      <div class="h-[calc(100vh-3.5rem)] sm:h-[calc(100vh-4rem)] overflow-y-auto">
        <AppSidebar />
      </div>
    </div>

    <!-- Main Content Area -->
    <div :class="[
      'flex-1 flex flex-col relative',
      showSidebar && !isMobile ? 'ml-64' : '',
      shouldShowRightSidebar ? 'mr-80' : ''
    ]">
      <AppHeader @toggle-sidebar="toggleMobileSidebar" :sidebar-open="showMobileSidebar" />

      <div ref="mainScrollArea" class="flex-1 mt-14 sm:mt-16 overflow-y-auto">
        <!-- Mobile Sidebar Overlay (只在移动端显示) -->
        <Transition name="sidebar">
          <div v-if="showMobileSidebar && isMobile" class="fixed inset-0 z-50 lg:hidden" @click="closeMobileSidebar">
            <div class="fixed inset-0 bg-black/50" />
            <div
              class="fixed left-0 top-14 sm:top-16 h-[calc(100dvh-3.5rem)] sm:h-[calc(100dvh-4rem)] w-56 sm:w-60 lg:w-64 max-w-[80vw] bg-sidebar shadow-xl rounded-r-2xl overflow-y-auto"
              @click.stop>
              <AppSidebar @close="closeMobileSidebar" />
            </div>
          </div>
        </Transition>

        <!-- Main Content (共用一个 router-view) -->
        <div class="h-full">
          <div class="px-3 sm:px-4 py-3 sm:py-6 max-w-6xl mx-auto h-full">
            <div id="main-content" tabindex="-1"
              class="min-h-[calc(100vh-8rem)] sm:min-h-[calc(100vh-9rem)] focus:outline-none">
              <router-view v-slot="{ Component, route }">
                <Transition name="page" mode="out-in">
                  <component :is="Component" :key="route.fullPath" v-if="Component" />
                </Transition>
              </router-view>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer - 只在主内容区域显示 -->
      <AppFooter />
    </div>

    <!-- 固定定位的右侧边栏内容 -->
    <div v-if="shouldShowRightSidebar"
      class="fixed top-14 sm:top-16 right-0 h-[calc(100dvh-3.5rem)] sm:h-[calc(100dvh-4rem)] w-80 overflow-y-auto p-3 sm:p-4 z-10 bg-sidebar border-l border-sidebar-border scrollbar-hide">
      <!-- 社区页面显示社区边栏 -->
      <CommunitySidebar v-if="isCommunityPage" />

      <!-- 其他页面显示默认边栏内容 -->
      <div v-else class="flex flex-col divide-y divide-sidebar-border">
        <!-- 热门话题卡片 -->
        <div class="py-6 first:pt-0 last:pb-0">
          <div class="px-2">
            <div class="flex items-center gap-2 mb-3">
              <div class="w-2 h-2 bg-orange-500 rounded-full"></div>
              <h3 class="font-semibold text-foreground">热门话题</h3>
            </div>
            <div class="space-y-2">
              <button
                class="w-full text-left text-sm text-muted-foreground hover:text-foreground hover:bg-accent/50 px-2 py-1.5 rounded transition-colors cursor-pointer">
                <span class="text-primary font-medium">#技术讨论</span>
                <span class="text-xs ml-2">1.2k 讨论</span>
              </button>
              <button
                class="w-full text-left text-sm text-muted-foreground hover:text-foreground hover:bg-accent/50 px-2 py-1.5 rounded transition-colors cursor-pointer">
                <span class="text-primary font-medium">#生活分享</span>
                <span class="text-xs ml-2">856 讨论</span>
              </button>
              <button
                class="w-full text-left text-sm text-muted-foreground hover:text-foreground hover:bg-accent/50 px-2 py-1.5 rounded transition-colors cursor-pointer">
                <span class="text-primary font-medium">#学习交流</span>
                <span class="text-xs ml-2">634 讨论</span>
              </button>
            </div>
          </div>
        </div>

        <!-- 推荐社区卡片 -->
        <div class="py-6 first:pt-0 last:pb-0">
          <div class="px-2">
            <div class="flex items-center gap-2 mb-3">
              <div class="w-2 h-2 bg-blue-500 rounded-full"></div>
              <h3 class="font-semibold text-foreground">推荐社区</h3>
            </div>
            <div class="space-y-3">
              <div class="group cursor-pointer">
                <div class="flex items-center gap-2 mb-1">
                  <div
                    class="w-8 h-8 bg-blue-100 text-blue-600 dark:bg-blue-500/20 dark:text-blue-400 rounded-full flex items-center justify-center text-xs font-bold shrink-0">
                    程</div>
                  <div class="flex-1 min-w-0">
                    <div class="text-sm font-medium text-foreground group-hover:text-primary transition-colors">
                      g/程序员</div>
                    <div class="text-xs text-muted-foreground">12.5k 成员 · 技术交流</div>
                  </div>
                </div>
              </div>
              <div class="group cursor-pointer">
                <div class="flex items-center gap-2 mb-1">
                  <div
                    class="w-8 h-8 bg-green-100 text-green-600 dark:bg-green-500/20 dark:text-green-400 rounded-full flex items-center justify-center text-xs font-bold shrink-0">
                    摄</div>
                  <div class="flex-1 min-w-0">
                    <div class="text-sm font-medium text-foreground group-hover:text-primary transition-colors">
                      g/摄影</div>
                    <div class="text-xs text-muted-foreground">8.9k 成员 · 摄影分享</div>
                  </div>
                </div>
              </div>
              <div class="group cursor-pointer">
                <div class="flex items-center gap-2 mb-1">
                  <div
                    class="w-8 h-8 bg-orange-100 text-orange-600 dark:bg-orange-500/20 dark:text-orange-400 rounded-full flex items-center justify-center text-xs font-bold shrink-0">
                    美</div>
                  <div class="flex-1 min-w-0">
                    <div class="text-sm font-medium text-foreground group-hover:text-primary transition-colors">
                      g/美食</div>
                    <div class="text-xs text-muted-foreground">15.2k 成员 · 美食文化</div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 社区活跃度卡片 -->
        <div class="py-6 first:pt-0 last:pb-0">
          <div class="px-2">
            <div class="flex items-center gap-2 mb-3">
              <div class="w-2 h-2 bg-green-500 rounded-full"></div>
              <h3 class="font-semibold text-foreground">社区活跃度</h3>
            </div>
            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-sm text-muted-foreground">在线用户</span>
                <span class="text-sm font-medium text-primary">1,234</span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-sm text-muted-foreground">今日发帖</span>
                <span class="text-sm font-medium">856</span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-sm text-muted-foreground">今日评论</span>
                <span class="text-sm font-medium">2,341</span>
              </div>
              <div class="w-full bg-muted rounded-full h-2 mt-2">
                <div class="bg-primary h-2 rounded-full" style="width: 75%">
                </div>
              </div>
              <div class="text-xs text-muted-foreground text-center">活跃度较高</div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Scroll to Top Button -->
    <Transition enter-active-class="transition duration-300 ease-out" enter-from-class="translate-y-10 opacity-0"
      enter-to-class="translate-y-0 opacity-100" leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-y-0 opacity-100" leave-to-class="translate-y-10 opacity-0">
      <button v-if="showScrollTop" @click="scrollToTop" :class="[
        'fixed bottom-10 z-50 p-3 rounded-full bg-primary text-primary-foreground shadow-lg hover:bg-green-700 hover:-translate-y-1 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-green-500 transition-all duration-300',
        shouldShowRightSidebar ? 'right-88' : 'right-6 sm:right-10'
      ]" aria-label="回到顶部">
        <ArrowUp class="w-5 h-5" />
      </button>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useScroll, useWindowScroll } from '@vueuse/core'
import { ArrowUp } from 'lucide-vue-next'
import AppHeader from '@/components/layout/AppHeader.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import AppFooter from '@/components/layout/AppFooter.vue'
import CommunitySidebar from '@/components/layout/CommunitySidebar.vue'

const route = useRoute()
const showMobileSidebar = ref(false)
const isMobile = ref(false)
const windowWidth = ref(0)
const mainScrollArea = ref<HTMLElement | null>(null)

// Scroll tracking (track both element and window to cover all layout scenarios)
const { y: elementY } = useScroll(mainScrollArea, { behavior: 'smooth' })
const { y: windowY } = useWindowScroll({ behavior: 'smooth' })

const showScrollTop = computed(() => elementY.value > 400 || windowY.value > 400)

const scrollToTop = () => {
  elementY.value = 0
  windowY.value = 0
}

const showSidebar = computed(() => {
  return !['login', 'register'].includes(route.name as string)
})

const showRightSidebar = computed(() => {
  return showSidebar.value && ['home', 'hot', 'new', 'community'].includes(route.name as string)
})

// 计算是否应该显示右侧边栏（ResizablePanel 会自动处理宽度，所以只需要检查路由）
const shouldShowRightSidebar = computed(() => {
  return showRightSidebar.value && !isMobile.value
})

// 判断是否在社区页面
const isCommunityPage = computed(() => {
  return route.name === 'community'
})

const checkMobile = () => {
  windowWidth.value = window.innerWidth
  isMobile.value = windowWidth.value < 1024
  if (!isMobile.value) {
    showMobileSidebar.value = false
  }
}

const toggleMobileSidebar = () => {
  if (isMobile.value) {
    showMobileSidebar.value = !showMobileSidebar.value
  }
}

const closeMobileSidebar = () => {
  showMobileSidebar.value = false
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)

  // Listen for custom close sidebar event
  document.addEventListener('close-mobile-sidebar', closeMobileSidebar)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
  document.removeEventListener('close-mobile-sidebar', closeMobileSidebar)
})
</script>

<style scoped>
.sidebar-enter-active,
.sidebar-leave-active {
  transition: all 0.2s cubic-bezier(0.25, 0.46, 0.45, 0.94);
}

.sidebar-enter-from,
.sidebar-leave-to {
  opacity: 0;
}

.sidebar-enter-from .fixed.left-0,
.sidebar-leave-to .fixed.left-0 {
  transform: translateX(-100%);
}

.sidebar-enter-active .fixed.left-0,
.sidebar-leave-active .fixed.left-0 {
  transition: transform 0.2s cubic-bezier(0.25, 0.46, 0.45, 0.94);
}

/* 页面切换动画 */
.page-enter-active,
.page-leave-active {
  transition: opacity 0.2s ease-in-out;
}

.page-enter-from,
.page-leave-to {
  opacity: 0;
}
</style>
