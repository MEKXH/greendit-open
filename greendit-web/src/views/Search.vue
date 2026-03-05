<template>
  <div class="max-w-4xl mx-auto">
    <Tabs v-model="activeTab" class="w-full">
      <div class="bg-card rounded-lg shadow-sm border border-border p-6 mb-6">
        <div class="flex items-center space-x-4">
          <div class="flex-1">
            <Input v-model="searchQuery" type="text" placeholder="搜索帖子、社区、用户..." aria-label="搜索帖子、社区、用户"
              class="focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-green-500 focus-visible:border-green-500"
              @keydown.enter="performSearch" />
          </div>
          <Button @click="performSearch" class="bg-primary hover:bg-primary/90 text-primary-foreground">
            搜索
          </Button>
        </div>

        <div class="mt-6">
          <TabsList class="grid w-full grid-cols-3 max-w-100">
            <TabsTrigger v-for="tab in tabs" :key="tab.id" :value="tab.id">
              {{ tab.name }}
            </TabsTrigger>
          </TabsList>
        </div>
      </div>

      <div v-if="isLoading" class="flex justify-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500" role="status" aria-label="正在搜索">
        </div>
      </div>

      <div v-else-if="!hasSearched" class="text-center py-12">
        <Search class="mx-auto h-12 w-12 text-muted-foreground mb-4" />
        <h2 class="text-xl font-semibold text-muted-foreground mb-2">搜索内容</h2>
        <p class="text-muted-foreground">输入关键词来搜索帖子、社区或用户</p>
      </div>

      <div v-else-if="results.length === 0" class="text-center py-12">
        <AlertTriangle class="mx-auto h-12 w-12 text-muted-foreground mb-4" />
        <h2 class="text-xl font-semibold text-muted-foreground mb-2">没有找到结果</h2>
        <p class="text-muted-foreground">尝试使用不同的关键词</p>
      </div>

      <div v-else class="space-y-4">
        <!-- Posts Results -->
        <TabsContent value="posts" class="space-y-4 mt-0">
          <PostCard v-for="post in results.filter(r => r.type === 'post')" :key="post.id" :post="post"
            @upvote="handleUpvote" @downvote="handleDownvote" @save="handleSave" />
        </TabsContent>

        <!-- Communities Results -->
        <TabsContent value="communities" class="space-y-4 mt-0">
          <div v-for="community in results.filter(r => r.type === 'community')" :key="community.id"
            class="bg-card rounded-lg shadow-sm border border-border p-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center">
                  <span class="text-lg font-bold text-primary">
                    {{ community.name.charAt(0).toUpperCase() }}
                  </span>
                </div>
                <div>
                  <router-link :to="`/g/${community.name}`"
                    class="text-lg font-semibold text-foreground hover:text-primary transition-colors">
                    g/{{ community.name }}
                  </router-link>
                  <p class="text-muted-foreground">{{ community.title }}</p>
                  <p class="text-sm text-muted-foreground mt-1">{{ community.description }}</p>
                </div>
              </div>

              <div class="flex items-center space-x-4">
                <span class="text-sm text-muted-foreground">{{ formatNumber(community.memberCount) }}
                  成员</span>
                <Button :variant="community.isSubscribed ? 'secondary' : 'default'" size="sm">
                  {{ community.isSubscribed ? '已加入' : '加入' }}
                </Button>
              </div>
            </div>
          </div>
        </TabsContent>

        <!-- Users Results -->
        <TabsContent value="users" class="space-y-4 mt-0">
          <div v-for="user in results.filter(r => r.type === 'user')" :key="user.id"
            class="bg-card rounded-lg shadow-sm border border-border p-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center space-x-4">
                <div class="w-12 h-12 bg-green-100 dark:bg-green-900/30 rounded-full flex items-center justify-center">
                  <User class="w-6 h-6 text-primary" />
                </div>
                <div>
                  <router-link :to="`/user/${user.username}`"
                    class="text-lg font-semibold text-foreground hover:text-primary transition-colors">
                    u/{{ user.username }}
                  </router-link>
                  <p class="text-sm text-muted-foreground">加入于 {{ formatDate(user.createdAt) }}</p>
                </div>
              </div>

              <Button variant="outline" size="sm">
                查看资料
              </Button>
            </div>
          </div>
        </TabsContent>
      </div>
    </Tabs>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Search, AlertTriangle, User } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import PostCard from '@/components/PostCard.vue'
import { usePostStore } from '@/stores/post'

const route = useRoute()
const router = useRouter()
const postStore = usePostStore()

const searchQuery = ref('')
const activeTab = ref('posts')
const isLoading = ref(false)
const hasSearched = ref(false)
const results = ref<any[]>([])

const tabs = [
  { id: 'posts', name: '帖子' },
  { id: 'communities', name: '社区' },
  { id: 'users', name: '用户' }
]

onMounted(() => {
  const query = route.query.q as string
  if (query) {
    searchQuery.value = query
    performSearch()
  }
})

// Automatically trigger search when tab changes if we have a query
watch(activeTab, () => {
  if (searchQuery.value.trim()) {
    performSearch()
  }
})

const performSearch = async () => {
  if (!searchQuery.value.trim()) return

  try {
    isLoading.value = true
    hasSearched.value = true

    // Update URL
    router.replace({ query: { q: searchQuery.value.trim() } })

    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 1000))

    // 根据搜索类型生成模拟结果
    if (activeTab.value === 'posts') {
      // 生成模拟帖子数据
      results.value = [
        {
          id: 1,
          title: searchQuery.value.trim() + ' - 帖子1',
          content: '这是一个搜索结果帖子',
          user: { id: 1, username: 'user1', karma: 100 },
          community: { id: 1, name: 'test' },
          vote_count: 10,
          comment_count: 5,
          created_at: new Date().toISOString(),
          type: 'post'
        },
        {
          id: 2,
          title: searchQuery.value.trim() + ' - 帖子2',
          content: '这是另一个搜索结果帖子',
          user: { id: 2, username: 'user2', karma: 50 },
          community: { id: 1, name: 'test' },
          vote_count: 5,
          comment_count: 2,
          created_at: new Date().toISOString(),
          type: 'post'
        }
      ]
    } else if (activeTab.value === 'communities') {
      // 生成模拟社区数据
      results.value = [
        {
          id: 1,
          name: searchQuery.value.trim(),
          title: searchQuery.value.trim() + ' 社区',
          description: '这是一个关于 ' + searchQuery.value.trim() + ' 的社区',
          memberCount: 1000,
          isSubscribed: false,
          type: 'community'
        },
        {
          id: 2,
          name: searchQuery.value.trim() + '2',
          title: searchQuery.value.trim() + ' 社区2',
          description: '这是另一个关于 ' + searchQuery.value.trim() + ' 的社区',
          memberCount: 500,
          isSubscribed: false,
          type: 'community'
        }
      ]
    } else if (activeTab.value === 'users') {
      // 模拟用户数据
      const mockUsers = [
        {
          id: 1,
          username: searchQuery.value.trim() + '1',
          createdAt: new Date().toISOString(),
          type: 'user'
        },
        {
          id: 2,
          username: searchQuery.value.trim() + '2',
          createdAt: new Date().toISOString(),
          type: 'user'
        },
        {
          id: 3,
          username: searchQuery.value.trim() + '3',
          createdAt: new Date().toISOString(),
          type: 'user'
        }
      ] as any[]
      results.value = mockUsers
    }

  } catch (error) {
    console.error('Search error:', error)
    results.value = []
  } finally {
    isLoading.value = false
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
    month: 'long'
  })
}
</script>