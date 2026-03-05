<template>
  <div class="max-w-4xl mx-auto">
    <div v-if="isLoading" class="flex justify-center py-8">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-green-500"></div>
    </div>

    <div v-else-if="userProfile" class="space-y-6">
      <!-- User Profile Header -->
      <UserProfileHeader :user-profile="userProfile" :user-stats="userStats" :follow-stats="followStats"
        :is-own-profile="isOwnProfile" @send-message="sendMessage" />

      <!-- Tabs -->
      <Card>
        <CardContent class="p-0">
          <Tabs :default-value="tabs[0]?.id" class="w-full" @update:model-value="handleTabChange">
            <TabsList class="grid max-w-full mx-auto text-sm"
              :style="{ gridTemplateColumns: `repeat(${tabs.length}, minmax(0, 1fr))` }">
              <TabsTrigger v-for="tab in tabs" :key="tab.id" :value="tab.id"
                class="text-xs sm:text-sm px-2 sm:px-4 py-1.5 min-w-0 truncate">
                {{ tab.name }}
              </TabsTrigger>
            </TabsList>

            <!-- Posts Tab -->
            <TabsContent value="posts">
              <UserPosts :user-posts="userPosts" @upvote="handleUpvote" @downvote="handleDownvote" @save="handleSave" />
            </TabsContent>

            <!-- Comments Tab -->
            <TabsContent value="comments">
              <UserComments :user-comments="userComments" />
            </TabsContent>

            <!-- Communities Tab (only for own profile) -->
            <TabsContent v-if="isOwnProfile" value="communities">
              <UserCommunities :owned-communities="ownedCommunities" :joined-communities="joinedCommunities"
                :displayed-owned-communities="displayedOwnedCommunities"
                :displayed-joined-communities="displayedJoinedCommunities" :show-all-owned="showAllOwned"
                :show-all-joined="showAllJoined" :format-number="formatNumber"
                @toggle-owned-expanded="toggleOwnedExpanded" @toggle-joined-expanded="toggleJoinedExpanded" />
            </TabsContent>

            <!-- Saved Tab (only for own profile) -->
            <TabsContent v-if="isOwnProfile" value="saved" class="p-4 sm:p-6">
              <div v-if="savedPosts.length === 0" class="text-center py-8">
                <Bookmark class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
                <p class="text-muted-foreground">还没有收藏任何帖子</p>
              </div>

              <div v-else class="space-y-4">
                <PostCard v-for="post in savedPosts" :key="post.id" :post="post" @upvote="handleUpvote"
                  @downvote="handleDownvote" @save="handleSave" />
              </div>
            </TabsContent>

            <!-- About Tab -->
            <TabsContent value="about">
              <UserAbout :user-profile="userProfile" :user-stats="userStats" :is-own-profile="isOwnProfile"
                :joined-communities="joinedCommunities" :owned-communities="ownedCommunities"
                :should-show-field="shouldShowField" :is-private-field="isPrivateField"
                :has-private-fields="hasPrivateFields" :format-birthday="formatBirthday" :format-gender="formatGender"
                :format-date="formatDate" />
            </TabsContent>

            <!-- Followers Tab -->
            <TabsContent value="followers" class="p-4 sm:p-6">
              <div v-if="isLoadingFollowers" class="flex justify-center py-8">
                <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500"></div>
              </div>
              <div v-else-if="followers.length === 0" class="text-center py-8">
                <Users class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
                <p class="text-muted-foreground">还没有关注者</p>
              </div>
              <div v-else class="divide-y divide-border">
                <UserListItem v-for="follower in followers" :key="follower.id" :user="follower" />
              </div>
            </TabsContent>

            <!-- Following Tab -->
            <TabsContent value="following" class="p-4 sm:p-6">
              <div v-if="isLoadingFollowing" class="flex justify-center py-8">
                <div class="animate-spin rounded-full h-6 w-6 border-b-2 border-green-500"></div>
              </div>
              <div v-else-if="following.length === 0" class="text-center py-8">
                <UserPlus class="mx-auto h-12 w-12 text-gray-400 dark:text-muted-foreground mb-2" />
                <p class="text-muted-foreground">还没有关注任何人</p>
              </div>
              <div v-else class="divide-y divide-border">
                <UserListItem v-for="user in following" :key="user.id" :user="user" />
              </div>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>
    </div>

    <div v-else class="text-center py-12">
      <AlertTriangle class="mx-auto h-12 w-12 text-gray-400 mb-4" />
      <h2 class="text-xl font-semibold text-gray-700 mb-2">用户不存在</h2>
      <p class="text-gray-500">抱歉，找不到这个用户。</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { User, FileText, MessageCircle, Bookmark, AlertTriangle, Users, UserPlus } from 'lucide-vue-next'
import { Card, CardContent } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import PostCard from '@/components/PostCard.vue'
import UserProfileHeader from '@/components/user/UserProfileHeader.vue'
import UserPosts from '@/components/user/UserPosts.vue'
import UserComments from '@/components/user/UserComments.vue'
import UserAbout from '@/components/user/UserAbout.vue'
import UserCommunities from '@/components/user/UserCommunities.vue'
import UserListItem from '@/components/user/UserListItem.vue'
import { useFollowStats, useFollowerList, useFollowingList } from '@/composables/useUserFollow'
import { useAuthStore } from '@/stores/auth'
import { usePostStore } from '@/stores/post'
import type { User as UserType, Post, Comment, Community } from '@/types/entities'
import * as userApi from '@/api/user'
import * as authApi from '@/api/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const postStore = usePostStore()
const { stats: followStats, fetchStats: fetchFollowStats } = useFollowStats()
const { followers, isLoading: isLoadingFollowers, fetchFollowers } = useFollowerList()
const { following, isLoading: isLoadingFollowing, fetchFollowing } = useFollowingList()

const username = computed(() => route.params.username as string)
const isLoading = ref(true)

// User data
const userProfile = ref<UserType | null>(null)
const userStats = ref({
  postCount: 0,
  commentCount: 0,
  communityCount: 0,
  karma: 0,
  joinDate: new Date()
})

// Tab-related data
const userPosts = ref<Post[]>([])
const userComments = ref<Comment[]>([])
const savedPosts = ref<Post[]>([])
const ownedCommunities = ref<Community[]>([])
const joinedCommunities = ref<Community[]>([])

// UI state for communities tab
const showAllOwned = ref(false)
const showAllJoined = ref(false)

// Computed properties
const isOwnProfile = computed(() => {
  return authStore.user?.username === username.value
})

const tabs = computed(() => {
  const baseTabs = [
    { id: 'posts', name: '帖子', icon: FileText },
    { id: 'comments', name: '评论', icon: MessageCircle },
    { id: 'followers', name: '关注者', icon: Users },
    { id: 'following', name: '正在关注', icon: UserPlus },
    { id: 'about', name: '关于', icon: User }
  ]

  if (isOwnProfile.value) {
    baseTabs.splice(2, 0, { id: 'saved', name: '收藏', icon: Bookmark })
    baseTabs.splice(3, 0, { id: 'communities', name: '社区', icon: Users })
  }

  return baseTabs
})

const displayedOwnedCommunities = computed(() => {
  return showAllOwned.value ? ownedCommunities.value : ownedCommunities.value.slice(0, 3)
})

const displayedJoinedCommunities = computed(() => {
  return showAllJoined.value ? joinedCommunities.value : joinedCommunities.value.slice(0, 3)
})

const hasPrivateFields = computed(() => {
  if (!userProfile.value) return false
  const privacy = userProfile.value.privacy_settings
  if (!privacy) return false

  // 检查是否有任何隐私字段被设置为不显示
  const privateFields = Object.keys(privacy).filter(key => privacy[key as keyof typeof privacy] === false)
  return privateFields.length > 0
})

onMounted(async () => {
  await loadUserData()
})

// Load user data with real API
const loadUserData = async () => {
  try {
    isLoading.value = true

    // 获取用户基本信息
    // 如果是查看自己的主页,使用 /auth/profile 获取完整信息
    // 如果是查看其他用户,使用 /users/{username} 获取公开信息
    let userData
    if (isOwnProfile.value) {
      // 查看自己的主页,获取完整信息(包括所有私有字段)
      userData = await authApi.getProfile()
    } else {
      // 查看其他用户,获取公开信息(根据隐私设置过滤)
      userData = await userApi.getUser(username.value)
    }

    userProfile.value = {
      id: userData.id,
      username: userData.username,
      email: userData.email,
      bio: userData.bio,
      avatar: userData.avatar,
      created_at: userData.created_at,
      karma: userData.karma,
      online_status: userData.online_status,
      // 个人信息字段(可能因隐私设置而不存在)
      age: userData.age,
      gender: userData.gender,
      address: userData.address,
      birthday: userData.birthday,
      website: userData.website,
      occupation: userData.occupation,
      interests: userData.interests,
      // 隐私设置(只有查看自己主页时才有)
      privacy_settings: userData.privacy_settings,
    } as UserType

    // 设置用户统计信息
    userStats.value = {
      postCount: 0, // 后端返回后更新
      commentCount: 0,
      communityCount: 0,
      karma: userData.karma,
      joinDate: userData.created_at ? new Date(userData.created_at) : new Date()
    }

    // 并行加载用户内容
    const loadPromises = []

    // 加载用户帖子
    loadPromises.push(
      userApi.getUserPosts(username.value, { page: 1, page_size: 20 })
        .then(response => {
          userPosts.value = (response.data || []) as any as Post[]
          userStats.value.postCount = response.pagination?.total || userPosts.value.length
        })
        .catch(err => {
          console.error('Failed to load user posts:', err)
          userPosts.value = []
        })
    )

    // 加载用户评论
    loadPromises.push(
      userApi.getUserComments(username.value, { page: 1, page_size: 20 })
        .then(response => {
          userComments.value = (response.data || []) as any as Comment[]
          userStats.value.commentCount = response.pagination?.total || userComments.value.length
        })
        .catch(err => {
          console.error('Failed to load user comments:', err)
          userComments.value = []
        })
    )

    // 加载关注统计
    loadPromises.push(
      fetchFollowStats(username.value).catch(err => {
        console.error('Failed to load follow stats:', err)
      })
    )

    // 如果是自己的主页,加载收藏的帖子
    if (isOwnProfile.value) {
      loadPromises.push(
        userApi.getSavedPosts(username.value, { page: 1, page_size: 20 })
          .then(response => {
            savedPosts.value = (response.data || []) as any as Post[]
          })
          .catch(err => {
            console.error('Failed to load saved posts:', err)
            savedPosts.value = []
          })
      )

      // 加载创建的社区
      loadPromises.push(
        userApi.getUserOwnedCommunities(username.value)
          .then(communities => {
            // 将 CommunityDTO 转换为 Community 格式
            ownedCommunities.value = (communities || []).map(community => ({
              id: community.id,
              name: community.name,
              title: community.title,
              display_name: community.title, // 兼容旧字段
              description: community.description,
              icon: community.icon,
              banner: community.banner,
              category: community.category,
              language: community.language,
              rules: community.rules,
              guidelines: community.guidelines,
              subscribers: community.subscribers,
              member_count: community.subscribers, // 兼容旧字段
              post_count: community.post_count,
              is_private: community.is_private,
              is_archived: community.is_archived,
              require_approval: community.require_approval,
              is_subscribed: true, // 创建者默认已订阅
              owner_id: community.owner_id,
              creator: community.user,
              created_at: community.created_at,
              updated_at: community.updated_at,
            }))
            userStats.value.communityCount = ownedCommunities.value.length
          })
          .catch(err => {
            console.error('Failed to load owned communities:', err)
            ownedCommunities.value = []
          })
      )

      // 加载订阅的社区
      loadPromises.push(
        userApi.getUserSubscriptions(username.value)
          .then(communities => {
            // 将 CommunityDTO 转换为 Community 格式
            joinedCommunities.value = (communities || []).map(community => ({
              id: community.id,
              name: community.name,
              title: community.title,
              display_name: community.title, // 兼容旧字段
              description: community.description,
              icon: community.icon,
              banner: community.banner,
              category: community.category,
              language: community.language,
              rules: community.rules,
              guidelines: community.guidelines,
              subscribers: community.subscribers,
              member_count: community.subscribers, // 兼容旧字段
              post_count: community.post_count,
              is_private: community.is_private,
              is_archived: community.is_archived,
              require_approval: community.require_approval,
              is_subscribed: true, // 订阅者默认已订阅
              owner_id: community.owner_id,
              creator: community.user,
              created_at: community.created_at,
              updated_at: community.updated_at,
            }))
          })
          .catch(err => {
            console.error('Failed to load subscriptions:', err)
            joinedCommunities.value = []
          })
      )
    }

    // 等待所有内容加载完成
    await Promise.allSettled(loadPromises)

  } catch (error: any) {
    console.error('Failed to load user data:', error)
    // 如果是404错误,用户不存在
    if (error?.response?.status === 404) {
      userProfile.value = null
    }
  } finally {
    isLoading.value = false
  }
}

const handleTabChange = async (tabId: string | number) => {
  if (tabId === 'followers' && followers.value.length === 0) {
    await fetchFollowers(username.value)
  } else if (tabId === 'following' && following.value.length === 0) {
    await fetchFollowing(username.value)
  }
}

const handleUpvote = async (postId: number) => {
  try {
    await postStore.upvotePost(postId)
    // Update local post data in all lists
    const updatePost = (post: any) => {
      if (post.user_vote === 1) {
        // 取消赞
        post.vote_count -= 1
        post.user_vote = 0
      } else {
        // 赞
        const diff = post.user_vote === -1 ? 2 : 1
        post.vote_count += diff
        post.user_vote = 1
      }
    }

    const post = userPosts.value.find(p => p.id === postId)
    if (post) updatePost(post)

    const savedPost = savedPosts.value.find(p => p.id === postId)
    if (savedPost) updatePost(savedPost)
  } catch (error) {
    console.error('Failed to upvote post:', error)
  }
}

const handleDownvote = async (postId: number) => {
  try {
    await postStore.downvotePost(postId)
    // Update local post data in all lists
    const updatePost = (post: any) => {
      if (post.user_vote === -1) {
        // 取消踩
        post.vote_count += 1
        post.user_vote = 0
      } else {
        // 踩
        const diff = post.user_vote === 1 ? 2 : 1
        post.vote_count -= diff
        post.user_vote = -1
      }
    }

    const post = userPosts.value.find(p => p.id === postId)
    if (post) updatePost(post)

    const savedPost = savedPosts.value.find(p => p.id === postId)
    if (savedPost) updatePost(savedPost)
  } catch (error) {
    console.error('Failed to downvote post:', error)
  }
}

const handleSave = async (postId: number) => {
  try {
    const updatePost = (post: any) => {
      post.is_saved = !post.is_saved
    }

    // 先乐观更新UI
    const post = userPosts.value.find(p => p.id === postId)
    const savedPost = savedPosts.value.find(p => p.id === postId)
    const wasSaved = post?.is_saved || savedPost?.is_saved

    if (post) updatePost(post)
    if (savedPost) updatePost(savedPost)

    // 调用API
    if (wasSaved) {
      await userApi.unsavePost(postId)
    } else {
      await userApi.savePost(postId)
    }
  } catch (error) {
    console.error('Failed to save post:', error)
    // 如果失败,回滚UI更新
    const post = userPosts.value.find(p => p.id === postId)
    if (post) post.is_saved = !post.is_saved
    const savedPost = savedPosts.value.find(p => p.id === postId)
    if (savedPost) savedPost.is_saved = !savedPost.is_saved
  }
}

const sendMessage = () => {
  if (!userProfile.value) return

  // 跳转到消息页面，并传递用户名参数，用于预填新消息对话框
  router.push({
    name: 'messages',
    query: { to: userProfile.value.username }
  })
}

const formatDate = (date: string) => {
  const d = new Date(date)
  // 检查日期是否有效
  if (isNaN(d.getTime())) {
    return '未知日期'
  }
  return d.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

// 格式化数字显示
const formatNumber = (num: number) => {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M'
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K'
  }
  return num.toString()
}

// 展开收起功能实现
const toggleOwnedExpanded = () => {
  showAllOwned.value = !showAllOwned.value
}

const toggleJoinedExpanded = () => {
  showAllJoined.value = !showAllJoined.value
}

// 隐私设置逻辑
const shouldShowField = (field: string) => {
  if (!userProfile.value) return false

  // 如果是本人,显示所有字段
  if (isOwnProfile.value) {
    return userProfile.value[field as keyof typeof userProfile.value] !== undefined
  }

  // 如果是其他人,根据后端返回的数据决定是否显示
  // 后端已经根据隐私设置过滤了字段,如果字段存在就显示
  const value = userProfile.value[field as keyof typeof userProfile.value]
  return value !== undefined && value !== null && value !== ''
}

const isPrivateField = (field: string) => {
  if (!userProfile.value) return false
  if (!isOwnProfile.value) return false // 只有本人才能看到隐私标识

  // 这个函数用于在自己的主页上显示哪些字段是隐藏的
  // 可以通过检查字段是否为空来判断
  const value = userProfile.value[field as keyof typeof userProfile.value]
  return value === undefined || value === null || value === ''
}

// 格式化函数
const formatBirthday = (birthday?: string) => {
  if (!birthday) return '未设置'
  try {
    const date = new Date(birthday)
    const month = date.getMonth() + 1
    const day = date.getDate()

    // 如果是本人，显示完整日期
    if (isOwnProfile.value) {
      return date.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
      })
    }

    // 如果是其他人，只显示月日
    return `${month}月${day}日`
  } catch {
    return '未设置'
  }
}

const formatGender = (gender?: string) => {
  const genderMap = {
    male: '男',
    female: '女',
    other: '其他',
    prefer_not_to_say: '不便透露'
  }
  return genderMap[gender as keyof typeof genderMap] || gender || '未设置'
}
</script>