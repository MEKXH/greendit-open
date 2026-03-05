<template>
  <div class="max-w-6xl mx-auto px-3 sm:px-4">
    <div class="flex items-center justify-between mb-6">
      <div>
        <h1 class="text-2xl font-bold text-foreground">浏览社区</h1>
        <p class="text-muted-foreground mt-1">发现你感兴趣的社区</p>
      </div>
      <Button as-child class="bg-primary hover:bg-primary/90 text-primary-foreground">
        <router-link to="/create-community">
          创建社区
        </router-link>
      </Button>
    </div>

    <!-- Search and Filters -->
    <div class="bg-card rounded-lg shadow-sm border border-border p-3 mb-4">
      <!-- Desktop Layout -->
      <div class="hidden md:flex md:items-center">
        <div class="flex-1 max-w-md">
          <div class="relative">
            <Input v-model="searchQuery" type="text" placeholder="搜索社区..."
              class="pl-10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-green-500 focus-visible:border-green-500" />
            <Search
              class="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 dark:text-muted-foreground w-4 h-4" />
          </div>
        </div>

        <div class="flex items-center space-x-3 ml-auto">
          <Select v-model="sortBy">
            <SelectTrigger class="w-40 border-border">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="members">按成员数排序</SelectItem>
              <SelectItem value="name">按名称排序</SelectItem>
              <SelectItem value="created">按创建时间排序</SelectItem>
            </SelectContent>
          </Select>

          <div class="flex items-center space-x-2">
            <span class="text-sm text-muted-foreground">只看我的</span>
            <Switch v-model="showMineOnly" />
          </div>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="viewMode = viewMode === 'grid' ? 'list' : 'grid'"
                class="p-2 text-muted-foreground hover:text-primary">
                <component :is="viewMode === 'grid' ? List : Grid" class="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ viewMode === 'grid' ? '列表视图' : '网格视图' }}</p>
            </TooltipContent>
          </Tooltip>
        </div>
      </div>

      <!-- Mobile Layout -->
      <div class="flex md:hidden flex-col space-y-4">
        <div class="flex-1 max-w-md">
          <div class="relative">
            <Input v-model="searchQuery" type="text" placeholder="搜索社区..."
              class="pl-10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-green-500 focus-visible:border-green-500" />
            <Search
              class="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 dark:text-muted-foreground w-4 h-4" />
          </div>
        </div>

        <div class="flex items-center justify-between">
          <Select v-model="sortBy">
            <SelectTrigger class="flex-1 mr-2 border-border">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="members">按成员数排序</SelectItem>
              <SelectItem value="name">按名称排序</SelectItem>
              <SelectItem value="created">按创建时间排序</SelectItem>
            </SelectContent>
          </Select>

          <div class="flex items-center space-x-2">
            <span class="text-sm text-muted-foreground">只看我的</span>
            <Switch v-model="showMineOnly" />
          </div>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" @click="viewMode = viewMode === 'grid' ? 'list' : 'grid'"
                class="p-2 text-muted-foreground hover:text-primary ml-2">
                <component :is="viewMode === 'grid' ? List : Grid" class="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ viewMode === 'grid' ? '列表视图' : '网格视图' }}</p>
            </TooltipContent>
          </Tooltip>
        </div>
      </div>
    </div>

    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="filteredCommunities.length === 0" class="text-center py-12">
      <Users class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-4" />
      <p class="text-muted-foreground">{{ emptyStateMessage }}</p>
      <Button @click="refreshCommunities" class="mt-4 bg-primary hover:bg-primary/90 text-primary-foreground">
        刷新列表
      </Button>
    </div>

    <div v-else>
      <!-- Grid View -->
      <div v-if="viewMode === 'grid'" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4">
        <div v-for="community in filteredCommunities" :key="community.id"
          class="bg-card rounded-lg shadow-sm border border-border hover:border-green-200 dark:hover:border-green-700 transition-colors h-full flex flex-col">
          <div class="p-4 grow">
            <div class="flex items-start space-x-3 mb-3">
              <div
                class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
                <img v-if="community.icon" :src="community.icon" :alt="`${community.name} icon`"
                  class="w-full h-full object-cover" @error="handleImageError" />
                <span v-else class="text-base font-bold text-primary">
                  {{ community.name.charAt(0).toUpperCase() }}
                </span>
              </div>
              <div class="min-w-0">
                <router-link :to="`/g/${community.name}`"
                  class="text-base font-semibold text-foreground hover:text-primary transition-colors truncate block">
                  g/{{ community.name }}
                </router-link>
                <p class="text-sm text-muted-foreground truncate">{{ community.display_name }}</p>
              </div>
            </div>

            <p class="text-card-foreground mb-3 text-sm line-clamp-2">{{ community.description }}</p>

            <div class="flex items-center justify-between mt-auto pt-2">
              <span class="text-xs text-muted-foreground">{{ formatNumber(community.member_count) }}
                成员</span>

              <!-- 如果是创建者，显示"创建者"，否则显示订阅/已订阅按钮 -->
              <Button v-if="isOwner(community)" variant="outline" size="sm"
                class="border-green-600 text-green-600 cursor-default h-7 w-16 px-0 text-xs" disabled>
                创建者
              </Button>
              <Button v-else @click="toggleSubscription(community)"
                :variant="community.is_subscribed ? 'secondary' : 'default'" size="sm" :class="[
                  'h-7 w-16 px-0 text-xs',
                  !community.is_subscribed ? 'bg-primary hover:bg-primary/90 text-primary-foreground dark:bg-green-600 dark:hover:bg-green-700' : ''
                ]">
                {{ community.is_subscribed ? '已订阅' : '订阅' }}
              </Button>
            </div>
          </div>
        </div>
      </div>

      <!-- List View -->
      <div v-else class="bg-card rounded-lg shadow-sm border border-border">
        <div v-for="(community, index) in filteredCommunities" :key="community.id" :class="[
          'p-4 flex items-center justify-between',
          index < filteredCommunities.length - 1 ? 'border-b border-border' : ''
        ]">
          <div class="flex items-center space-x-3">
            <div
              class="w-10 h-10 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center shrink-0 overflow-hidden">
              <img v-if="community.icon" :src="community.icon" :alt="`${community.name} icon`"
                class="w-full h-full object-cover" @error="handleImageError" />
              <span v-else class="text-base font-bold text-primary">
                {{ community.name.charAt(0).toUpperCase() }}
              </span>
            </div>
            <div class="min-w-0">
              <router-link :to="`/g/${community.name}`"
                class="text-base font-semibold text-foreground hover:text-primary transition-colors truncate block">
                g/{{ community.name }}
              </router-link>
              <p class="text-sm text-muted-foreground truncate">{{ community.display_name }}</p>
              <p class="text-xs text-muted-foreground mt-1 line-clamp-1">{{ community.description }}
              </p>
            </div>
          </div>

          <div class="flex items-center space-x-3">
            <span class="text-xs text-muted-foreground">{{ formatNumber(community.member_count) }}
              成员</span>

            <!-- 如果是创建者，显示"创建者"，否则显示订阅/已订阅按钮 -->
            <Button v-if="isOwner(community)" variant="outline" size="sm"
              class="border-green-600 text-green-600 cursor-default h-7 w-16 px-0 text-xs" disabled>
              创建者
            </Button>
            <Button v-else @click="toggleSubscription(community)"
              :variant="community.is_subscribed ? 'secondary' : 'default'" size="sm" :class="[
                'h-7 w-16 px-0 text-xs',
                !community.is_subscribed ? 'bg-primary hover:bg-primary/90 text-primary-foreground dark:bg-green-600 dark:hover:bg-green-700' : ''
              ]">
              {{ community.is_subscribed ? '已订阅' : '订阅' }}
            </Button>
          </div>
        </div>
      </div>

      <div v-if="showMineOnly && isLoadingMore" class="flex justify-center mt-6 text-sm text-muted-foreground">
        正在加载你的社区，可能需要几秒...
      </div>

      <div v-if="hasMore && !showMineOnly" class="flex justify-center mt-6 text-sm text-muted-foreground">
        {{ isLoadingMore ? '加载中...' : '滚动到底部自动加载' }}
      </div>
      <div v-if="hasMore && !showMineOnly" ref="loadMoreTrigger" class="h-1"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, watch, onBeforeUnmount } from 'vue'
import { Search, Users, Grid, List } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { useCommunityStore } from '@/stores/community'
import { useAuthStore } from '@/stores/auth'
import type { Community } from '@/types/entities'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue, } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'

const communityStore = useCommunityStore()
const authStore = useAuthStore()

const isLoading = ref(true)
const isLoadingMore = ref(false)
const searchQuery = ref('')
const sortBy = ref('members')
const viewMode = ref<'grid' | 'list'>('grid')
const currentPage = ref(1)
const pageSize = ref(20)
const showMineOnly = ref(false)
const loadMoreTrigger = ref<HTMLElement | null>(null)
const loadMoreObserver = ref<IntersectionObserver | null>(null)

const communities = computed(() => communityStore.communities)
const hasMore = computed(() => communityStore.communitiesPagination?.has_next ?? false)

const filteredCommunities = computed(() => {
  let filtered = communities.value.filter(community => {
    if (showMineOnly.value) {
      const isMember = community.is_subscribed
      const isCreator = isOwner(community)
      if (!isMember && !isCreator) {
        return false
      }
    }
    const query = searchQuery.value.toLowerCase()
    return community.name.toLowerCase().includes(query) ||
      community.display_name.toLowerCase().includes(query) ||
      community.description.toLowerCase().includes(query)
  })

  // Sort communities
  switch (sortBy.value) {
    case 'members':
      filtered.sort((a, b) => (b.member_count || 0) - (a.member_count || 0))
      break
    case 'name':
      filtered.sort((a, b) => a.name.localeCompare(b.name))
      break
    case 'created':
      filtered.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
      break
  }

  return filtered
})

const emptyStateMessage = computed(() => {
  if (!showMineOnly.value) {
    return '没有找到符合条件的社区'
  }
  if (searchQuery.value.trim()) {
    return '你加入或创建的社区里没有匹配的结果'
  }
  return '你还没有加入或创建任何社区'
})

onMounted(async () => {
  try {
    currentPage.value = 1
    await communityStore.fetchCommunities({ page: currentPage.value, page_size: pageSize.value })
  } catch (error) {
    console.error('Failed to load communities:', error)
  } finally {
    isLoading.value = false
  }
})

const refreshCommunities = async () => {
  isLoading.value = true
  try {
    currentPage.value = 1
    await communityStore.fetchCommunities({ page: currentPage.value, page_size: pageSize.value })
  } catch (error) {
    console.error('Failed to refresh communities:', error)
  } finally {
    isLoading.value = false
  }
}

const loadMoreCommunities = async () => {
  if (isLoadingMore.value || !hasMore.value) return
  isLoadingMore.value = true
  try {
    const nextPage = currentPage.value + 1
    await communityStore.fetchCommunities({ page: nextPage, page_size: pageSize.value }, { append: true })
    currentPage.value = nextPage
  } catch (error) {
    console.error('Failed to load more communities:', error)
  } finally {
    isLoadingMore.value = false
  }
}

const loadAllCommunities = async () => {
  if (isLoadingMore.value || !hasMore.value) return
  isLoadingMore.value = true
  try {
    while (hasMore.value) {
      const nextPage = currentPage.value + 1
      await communityStore.fetchCommunities({ page: nextPage, page_size: pageSize.value }, { append: true })
      currentPage.value = nextPage
    }
  } catch (error) {
    console.error('Failed to load all communities:', error)
  } finally {
    isLoadingMore.value = false
  }
}

watch([showMineOnly, isLoading], async ([mineOnly, loading]) => {
  if (mineOnly && !loading) {
    await loadAllCommunities()
  }
})

const setupLoadMoreObserver = () => {
  if (loadMoreObserver.value) {
    loadMoreObserver.value.disconnect()
    loadMoreObserver.value = null
  }
  if (showMineOnly.value || !hasMore.value || !loadMoreTrigger.value) {
    return
  }
  loadMoreObserver.value = new IntersectionObserver(
    entries => {
      if (entries.some(entry => entry.isIntersecting)) {
        loadMoreCommunities()
      }
    },
    { rootMargin: '200px' }
  )
  loadMoreObserver.value.observe(loadMoreTrigger.value)
}

watch([loadMoreTrigger, hasMore, showMineOnly], () => {
  setupLoadMoreObserver()
})

onBeforeUnmount(() => {
  if (loadMoreObserver.value) {
    loadMoreObserver.value.disconnect()
  }
})

// 检查当前用户是否是社区的创建者
const isOwner = (community: Community) => {
  // 使用owner_id进行比较
  return authStore.user && community.owner_id && community.owner_id === authStore.user.id
}

const toggleSubscription = async (community: Community) => {
  try {
    if (community.is_subscribed) {
      await communityStore.unsubscribeFromCommunity(community.name) // 使用name而不是id
    } else {
      await communityStore.subscribeToCommunity(community.name) // 使用name而不是id
    }
  } catch (error) {
    console.error('Failed to toggle subscription:', error)
  }
}

const formatNumber = (num: number | undefined) => {
  if (num === undefined || num === null) {
    return '0'
  }
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

const handleImageError = (event: Event) => {
  const img = event.target as HTMLImageElement
  img.style.display = 'none' // 隐藏加载失败的图片
}
</script>

<style scoped>
.line-clamp-3 {
  overflow: hidden;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  line-clamp: 3;
}

.line-clamp-2 {
  overflow: hidden;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.line-clamp-1 {
  overflow: hidden;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 1;
  line-clamp: 1;
}
</style>
