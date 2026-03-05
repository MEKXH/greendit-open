<template>
  <div>
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="currentCommunity" class="space-y-4">
      <!-- Community Banner - 更紧凑的高度 -->
      <div v-if="currentCommunity.banner"
        class="relative h-24 md:h-32 lg:h-40 rounded-lg overflow-hidden bg-linear-to-r from-green-100 to-green-200 dark:from-green-900/30 dark:to-green-800/30">
        <img :src="currentCommunity.banner" :alt="`${currentCommunity.name} banner`" class="w-full h-full object-cover"
          @error="handleBannerError" />
        <div class="absolute inset-0 bg-linear-to-t from-black/20 to-transparent"></div>
      </div>

      <!-- Community Header - 响应式优化 -->
      <div class="bg-card rounded-lg shadow-sm border border-border p-4 md:p-6">
        <!-- 移动端垂直布局，桌面端水平布局 -->
        <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
          <!-- 社区信息 -->
          <div class="flex items-center space-x-3">
            <div
              class="w-12 h-12 md:w-14 md:h-14 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
              <img v-if="currentCommunity.icon" :src="currentCommunity.icon" :alt="`${currentCommunity.name} icon`"
                class="w-full h-full object-cover" @error="handleAvatarError" />
              <span class="text-lg md:text-xl font-bold text-primary"
                :style="{ display: currentCommunity.icon ? (showAvatarFallback ? 'flex' : 'none') : 'flex' }">
                {{ currentCommunity.name.charAt(0).toUpperCase() }}
              </span>
            </div>
            <div class="min-w-0 flex-1">
              <h1 class="text-xl md:text-2xl lg:text-3xl font-bold text-foreground truncate">
                g/{{ currentCommunity.name }}
              </h1>
              <p class="text-sm md:text-base text-muted-foreground truncate">{{
                currentCommunity.display_name }}</p>
            </div>
          </div>

          <!-- 操作按钮 - 响应式布局 -->
          <div class="flex items-center justify-end space-x-2 shrink-0">
            <Button v-if="isOwner" variant="outline" size="sm" class="border-green-600 text-green-600 cursor-default"
              disabled>
              创建者
            </Button>

            <Button v-else @click="toggleSubscription" size="sm"
              :class="currentCommunity.is_subscribed ? '' : 'bg-primary hover:bg-primary/90 text-primary-foreground'"
              :variant="currentCommunity.is_subscribed ? 'secondary' : 'default'">
              {{ currentCommunity.is_subscribed ? '已订阅' : '订阅社区' }}
            </Button>

            <!-- Subscription settings - only when subscribed -->
            <DropdownMenu v-if="currentCommunity.is_subscribed && !isOwner">
              <DropdownMenuTrigger as-child>
                <Button variant="ghost" size="sm" class="h-8 w-8 p-0">
                  <Settings class="w-4 h-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-48">
                <DropdownMenuItem @click="updateNotificationPref('all')">
                  <Bell class="w-4 h-4 mr-2" />
                  所有通知
                </DropdownMenuItem>
                <DropdownMenuItem @click="updateNotificationPref('none')">
                  <BellOff class="w-4 h-4 mr-2" />
                  关闭通知
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>

            <Button as-child size="sm" class="bg-primary hover:bg-primary/90 text-primary-foreground">
              <router-link :to="`/g/${currentCommunity.name}/submit`">
                发帖
              </router-link>
            </Button>
          </div>
        </div>

        <!-- 社区描述 -->
        <p v-if="currentCommunity.description" class="text-card-foreground mt-3 text-sm md:text-base">{{
          currentCommunity.description }}
        </p>

        <!-- 统计信息 -->
        <div class="flex items-center justify-between mt-3 pt-3 border-t border-border">
          <div class="flex items-center space-x-4 text-xs md:text-sm text-muted-foreground">
            <button @click="showSubscribersDialog = true" class="flex items-center hover:underline">
              <Users class="w-3 h-3 md:w-4 md:h-4 mr-1" />
              {{ formatNumber(currentCommunity.member_count || 0) }} 成员
            </button>
            <span class="hidden sm:inline">创建于 {{ formatDate(currentCommunity.created_at || '') }}</span>
          </div>
          <div class="flex items-center space-x-2">
            <span class="sm:hidden text-xs text-gray-400 dark:text-muted-foreground">{{
              formatDate(currentCommunity.created_at || '') }}</span>
            <!-- 更多操作菜单 - 仅创建者可见 -->
            <DropdownMenu v-if="isOwner">
              <DropdownMenuTrigger as-child>
                <Button variant="ghost" size="sm"
                  class="h-auto p-1 text-muted-foreground hover:text-gray-600 dark:hover:text-gray-300">
                  <MoreHorizontal class="w-3 h-3 md:w-4 md:h-4" />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem as-child>
                  <router-link :to="`/g/${currentCommunity.name}/settings`" class="flex items-center">
                    <Settings class="w-4 h-4 mr-2" />
                    社区设置
                  </router-link>
                </DropdownMenuItem>
                <DropdownMenuItem @click="showDeleteDialog"
                  class="text-red-600 dark:text-red-400 focus:text-red-600 dark:focus:text-red-400">
                  <Trash2 class="w-4 h-4 mr-2" />
                  删除社区
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>

        <!-- 移动端社区信息 - 仅在 lg 以下显示，集成在卡片内 -->
        <div v-if="hasCommunityInfo" class="lg:hidden mt-3 pt-3 border-t border-border">
          <button @click="isMobileInfoExpanded = !isMobileInfoExpanded"
            class="w-full flex items-center justify-between py-1 text-left">
            <div class="flex items-center gap-2">
              <Info class="w-3.5 h-3.5 text-primary" />
              <span class="text-xs font-medium text-muted-foreground">查看社区规则与公告</span>
            </div>
            <ChevronDown class="w-3.5 h-3.5 text-muted-foreground transition-transform duration-200"
              :class="{ 'rotate-180': isMobileInfoExpanded }" />
          </button>

          <Transition name="expand">
            <div v-if="isMobileInfoExpanded" class="mt-3 space-y-3">
              <!-- 社区规则 -->
              <div v-if="rulesArray.length > 0">
                <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-2">社区规则</h4>
                <ol class="space-y-1.5 pl-1">
                  <li v-for="(rule, index) in rulesArray" :key="index" class="flex text-xs">
                    <span class="text-muted-foreground mr-2 shrink-0">{{ index + 1 }}.</span>
                    <span class="text-foreground/80 leading-relaxed">{{ rule }}</span>
                  </li>
                </ol>
              </div>

              <!-- 社区公告 -->
              <div v-if="guidelinesArray.length > 0">
                <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-2">社区公告</h4>
                <div class="space-y-1.5">
                  <div v-for="(guideline, index) in guidelinesArray" :key="index"
                    class="text-xs text-foreground/80 leading-relaxed pl-2 border-l-2 border-blue-500/30">
                    {{ guideline }}
                  </div>
                </div>
              </div>

              <!-- 创建者信息 -->
              <div v-if="currentCommunity?.creator">
                <h4 class="text-xs font-semibold text-muted-foreground uppercase tracking-wide mb-2">管理团队</h4>
                <router-link :to="`/user/${currentCommunity.creator.username}`"
                  class="inline-flex items-center gap-2 py-1 rounded-lg hover:bg-accent/50 transition-colors">
                  <div
                    class="w-5 h-5 bg-linear-to-br from-green-500 to-teal-600 rounded-full flex items-center justify-center text-white text-xs font-bold overflow-hidden">
                    <img v-if="currentCommunity.creator.avatar" :src="currentCommunity.creator.avatar"
                      :alt="currentCommunity.creator.username" class="w-full h-full object-cover" />
                    <span v-else class="text-[10px]">{{ currentCommunity.creator.username.charAt(0).toUpperCase()
                      }}</span>
                  </div>
                  <span class="text-xs text-foreground">u/{{ currentCommunity.creator.username }}</span>
                  <span class="text-xs text-muted-foreground">(创建者)</span>
                </router-link>
              </div>
            </div>
          </Transition>
        </div>
      </div>

      <!-- Posts -->
      <div class="space-y-3">
        <!-- 排序选择器 - 更紧凑的设计 -->
        <div class="flex items-center justify-between bg-card rounded-lg shadow-sm border border-border p-3">
          <div class="flex items-center space-x-2">
            <span class="text-sm font-medium text-foreground">排序:</span>
            <Select v-model="sortBy" @update:model-value="handleSortChange">
              <SelectTrigger class="w-24 h-8 text-xs border-border">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="hot">热门</SelectItem>
                <SelectItem value="new">最新</SelectItem>
                <SelectItem value="top">最佳</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <span class="text-xs text-muted-foreground">{{ posts.length }} 个帖子</span>
        </div>

        <!-- 空状态优化 -->
        <div v-if="posts.length === 0" class="text-center py-8 bg-card rounded-lg border border-border">
          <MessageCircle class="mx-auto h-10 w-10 text-gray-400 dark:text-muted-foreground mb-3" />
          <p class="text-sm text-muted-foreground mb-3">这个社区还没有帖子</p>
          <Button as-child size="sm" class="bg-primary hover:bg-primary/90 text-primary-foreground">
            <router-link :to="`/g/${currentCommunity.name}/submit`">
              <Plus class="w-3 h-3 mr-1" />
              发布第一篇帖子
            </router-link>
          </Button>
        </div>

        <!-- 帖子列表 -->
        <div v-else class="space-y-3">
          <PostCard v-for="post in posts" :key="post.id" :post="post" @upvote="handleUpvote" @downvote="handleDownvote"
            @save="handleSave" />

          <!-- 加载更多按钮 -->
          <div v-if="hasMore" class="flex justify-center py-4">
            <Button @click="loadMore" :disabled="isLoadingMore" variant="outline" size="sm">
              <span v-if="isLoadingMore" class="flex items-center text-xs">
                <div class="animate-spin rounded-full h-3 w-3 border-b-2 border-current mr-2"></div>
                加载中...
              </span>
              <span v-else class="text-xs">加载更多</span>
            </Button>
          </div>
        </div>
      </div>
    </div>

    <div v-else class="text-center py-12">
      <AlertTriangle class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-4" />
      <h2 class="text-xl font-semibold text-card-foreground mb-2">社区不存在</h2>
      <p class="text-muted-foreground">抱歉，找不到这个社区。</p>
    </div>

    <!-- 删除确认对话框 -->
    <ConfirmDialog v-if="currentCommunity" v-model:isOpen="isDeleteDialogOpen" title="删除社区"
      :description="`确定要删除社区「g/${currentCommunity.name}」吗？删除后社区内的所有帖子也将被删除，且无法恢复。`" :isLoading="isDeleting"
      @confirm="handleDeleteCommunity" />

    <!-- 订阅者列表对话框 -->
    <SubscribersDialog v-if="currentCommunity" :is-open="showSubscribersDialog" :community-name="currentCommunity.name"
      @update:is-open="showSubscribersDialog = $event" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Users, MessageCircle, Plus, AlertTriangle, Trash2, MoreHorizontal, Info, ChevronDown, Settings, Bell, BellOff } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import PostCard from '@/components/PostCard.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import SubscribersDialog from '@/components/community/SubscribersDialog.vue'
import { useCommunityStore } from '@/stores/community'
import { usePostStore } from '@/stores/post'
import { useAuthStore } from '@/stores/auth'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue, } from '@/components/ui/select'
import { deleteCommunity, updateSubscriptionSettings } from '@/api/community'
import { toast } from 'vue-sonner'

const route = useRoute()
const router = useRouter()
const communityStore = useCommunityStore()
const postStore = usePostStore()
const authStore = useAuthStore()

const sortBy = ref('hot')
const isLoading = ref(true)
const isLoadingMore = ref(false)
const showAvatarFallback = ref(false)

// 删除相关状态
const isDeleteDialogOpen = ref(false)
const isDeleting = ref(false)

// 订阅者对话框状态
const showSubscribersDialog = ref(false)

// 移动端社区信息展开状态
const isMobileInfoExpanded = ref(false)

const community = computed(() => route.params.community as string)
const currentCommunity = computed(() => communityStore.currentCommunity)
const posts = computed(() => postStore.getPostsForView(sortBy.value as 'hot' | 'new' | 'top', undefined, community.value))
const hasMore = computed(() => postStore.getHasMoreForView(sortBy.value as 'hot' | 'new' | 'top', undefined, community.value))

// 检查当前用户是否是社区的创建者
const isOwner = computed(() => {
  return authStore.user && currentCommunity.value &&
    authStore.user.id === currentCommunity.value.owner_id
})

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

// 检查是否有社区信息需要显示
const hasCommunityInfo = computed(() => {
  return rulesArray.value.length > 0 ||
    guidelinesArray.value.length > 0 ||
    currentCommunity.value?.creator
})

// 定义 loadCommunity 函数（必须在 watch 之前定义）
const loadCommunity = async () => {
  try {
    isLoading.value = true
    await communityStore.fetchCommunity(community.value)
    await postStore.fetchPosts({
      community: community.value,
      sort: sortBy.value as any
    })
  } catch (error) {
    console.error('Failed to load community:', error)
  } finally {
    isLoading.value = false
  }
}

// 监听路由参数变化，当社区改变时重新加载数据
watch(() => route.params.community, async (newCommunity, oldCommunity) => {
  // 只有当社区真正改变时才加载（包括初始加载）
  if (newCommunity && newCommunity !== oldCommunity) {
    await loadCommunity()
  }
}, { immediate: true })

const loadMore = async () => {
  try {
    isLoadingMore.value = true
    await postStore.fetchMorePosts({
      community: community.value,
      sort: sortBy.value as any
    })
  } catch (error) {
    console.error('Failed to load more posts:', error)
  } finally {
    isLoadingMore.value = false
  }
}

const handleSortChange = () => {
  postStore.clearPosts()
  postStore.fetchPosts({
    community: community.value,
    sort: sortBy.value as any
  })
}

const toggleSubscription = async () => {
  if (!currentCommunity.value) return

  try {
    if (currentCommunity.value.is_subscribed) {
      await communityStore.unsubscribeFromCommunity(currentCommunity.value.name)
    } else {
      await communityStore.subscribeToCommunity(currentCommunity.value.name)
    }
  } catch (error) {
    console.error('Failed to toggle subscription:', error)
  }
}

const updateNotificationPref = async (pref: 'all' | 'none') => {
  if (!currentCommunity.value) return
  try {
    await updateSubscriptionSettings(currentCommunity.value.name, {
      notification_enabled: pref === 'all'
    })
    toast.success(pref === 'all' ? '已开启通知' : '已关闭通知')
  } catch {
    toast.error('更新通知设置失败')
  }
}

const handleUpvote = async (postId: number) => {
  try {
    await postStore.upvotePost(postId)
  } catch (error) {
    console.error('Failed to upvote post:', error)
  }
}

const handleDownvote = async (postId: number) => {
  try {
    await postStore.downvotePost(postId)
  } catch (error) {
    console.error('Failed to downvote post:', error)
  }
}

const handleSave = async (postId: number) => {
  try {
    await postStore.togglePostSave(postId)
  } catch (error) {
    console.error('Failed to save post:', error)
  }
}

const formatNumber = (num: number) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const formatDate = (date: string) => {
  return new Date(date).toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

const handleBannerError = (event: Event) => {
  const img = event.target as HTMLImageElement
  img.style.display = 'none' // 隐藏加载失败的图片，显示背景色
}

const handleAvatarError = (event: Event) => {
  const img = event.target as HTMLImageElement
  img.style.display = 'none' // 隐藏加载失败的图片
  showAvatarFallback.value = true // 显示默认头像占位符
}

// 显示删除对话框
const showDeleteDialog = () => {
  isDeleteDialogOpen.value = true
}

// 处理删除社区
const handleDeleteCommunity = async () => {
  if (!currentCommunity.value) return

  try {
    isDeleting.value = true
    await deleteCommunity(currentCommunity.value.name)
    toast.success('社区已删除')
    isDeleteDialogOpen.value = false

    // 跳转到首页
    router.push('/')
  } catch (error: any) {
    console.error('删除社区失败:', error)
    toast.error(error.response?.data?.message || '删除社区失败，请稍后重试')
  } finally {
    isDeleting.value = false
  }
}
</script>

<style scoped>
/* 展开/收起动画 */
.expand-enter-active,
.expand-leave-active {
  transition: all 0.2s ease-out;
  overflow: hidden;
}

.expand-enter-from,
.expand-leave-to {
  opacity: 0;
  max-height: 0;
}

.expand-enter-to,
.expand-leave-from {
  opacity: 1;
  max-height: 500px;
}
</style>
