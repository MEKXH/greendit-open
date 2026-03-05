/**
 * 帖子 Store
 * 管理帖子列表、详情、投票等功能，集成真实后端API
 * 采用标准化状态管理，确保单一数据源
 */

import { defineStore } from 'pinia'
import { ref, computed, reactive } from 'vue'
import type { Post, PostFilters } from '@/types/entities'
import type { PostListItemDTO, PostDetailDTO, PostListParams, UserVoteStatus } from '@/types/api'
import * as postApi from '@/api/post'
import * as communityApi from '@/api/community'
import { votePost } from '@/api/post'
import { savePost, unsavePost } from '@/api/user'
import { storeLogger } from '@/utils/logger'

interface PostListState {
  ids: number[]
  isLoading: boolean
  hasMore: boolean
  currentPage: number
  totalPages: number
  nextCursor?: string
}

/**
 * 将后端DTO转换为前端Post实体
 */
function convertPostListItemToEntity(dto: PostListItemDTO): Post {
  const user = dto.user ? {
    id: dto.user.id,
    username: dto.user.username,
    email: '',
    avatar: dto.user.avatar,
    karma: dto.user.karma,
    is_verified: dto.user.is_verified,
    created_at: '',
  } : {
    id: dto.user_id,
    username: 'Unknown',
    email: '',
    karma: 0,
    is_verified: false,
    created_at: '',
  }

  return {
    id: dto.id,
    title: dto.title,
    content: dto.summary || '', // 列表中使用summary作为content
    summary: dto.summary,
    user: user,
    community: dto.community ? {
      id: dto.community.id,
      name: dto.community.name,
      title: dto.community.name, // 使用name作为title
      display_name: dto.community.name,
      description: dto.community.description || '',
      subscribers: dto.community.subscribers,
      member_count: dto.community.subscribers,
      is_private: dto.community.is_private,
      created_at: '',
      owner_id: 0,
    } : undefined,
    created_at: dto.created_at,
    updated_at: dto.created_at,
    vote_count: dto.score,
    score: dto.score,
    comment_count: dto.comment_count,
    user_vote: dto.user_vote || 0, // 使用API返回的user_vote
    is_saved: dto.is_saved,
    view_count: dto.view_count,
    is_pinned: dto.is_pinned,
    status: dto.status,
    tags: dto.tags,
  }
}

/**
 * 将帖子详情DTO转换为前端Post实体
 */
function convertPostDetailToEntity(dto: PostDetailDTO): Post {
  // 将content_blocks转换为简单文本内容
  let content = dto.summary || ''
  if (dto.content_blocks && dto.content_blocks.length > 0) {
    const textBlocks = dto.content_blocks
      .filter(block => block.type === 'text')
      .map(block => block.content)
      .join('\n\n')
    content = textBlocks || content
  }

  const user = dto.user ? {
    id: dto.user.id,
    username: dto.user.username,
    email: '',
    avatar: dto.user.avatar,
    karma: dto.user.karma,
    is_verified: dto.user.is_verified,
    created_at: '',
  } : {
    id: dto.user_id,
    username: 'Unknown',
    email: '',
    karma: 0,
    is_verified: false,
    created_at: '',
  }

  return {
    id: dto.id,
    title: dto.title,
    content: content,
    summary: dto.summary,
    user: user,
    community: dto.community ? {
      id: dto.community.id,
      name: dto.community.name,
      title: dto.community.name, // 使用name作为title
      display_name: dto.community.name,
      description: dto.community.description || '',
      subscribers: dto.community.subscribers,
      member_count: dto.community.subscribers,
      is_private: dto.community.is_private,
      created_at: '',
      owner_id: 0,
    } : undefined,
    created_at: dto.created_at,
    updated_at: dto.updated_at,
    vote_count: dto.score,
    score: dto.score,
    comment_count: dto.comment_count,
    user_vote: dto.user_vote || 0, // 使用API返回的user_vote
    is_saved: dto.is_saved,
    view_count: dto.view_count,
    is_pinned: dto.is_pinned,
    status: dto.status,
    contentBlocks: dto.content_blocks,
    tags: dto.tags, // 确保 tags 也能正确传递
  }
}

/**
 * 将前端PostFilters转换为API PostListParams
 */
function convertFiltersToParams(filters: PostFilters = {}): PostListParams {
  // 映射前端排序选项到后端字段
  const sortMapping: Record<string, string> = {
    'hot': 'score',
    'new': 'created_at',
    'rising': 'created_at', // 上升帖子使用 created_at 配合特殊标识
    'top': 'score'
  }

  const orderDirectionMapping: Record<string, 'asc' | 'desc'> = {
    'hot': 'desc',
    'new': 'desc',
    'rising': 'desc',
    'top': 'desc'
  }

  return {
    order_by: sortMapping[filters.sort || 'hot'],
    order_direction: orderDirectionMapping[filters.sort || 'hot'],
    time_range: filters.time_range,
    community: filters.community,
    page: 1,
    page_size: 20,
    cursor: undefined,
  }
}

export const usePostStore = defineStore('post', () => {
  // 核心数据：标准化存储，ID -> Post 实体
  const postsById = reactive<Record<number, Post>>({})

  // 视图状态：存储不同筛选条件下的帖子ID列表
  const lists = ref<Record<string, PostListState>>({})

  // 当前选中的帖子ID（详情页使用）
  const currentPostId = ref<number | null>(null)

  // 辅助函数：获取列表缓存键
  const getListKey = (filters: PostFilters = {}) => {
    return `${filters.sort || 'hot'}_${filters.time_range || ''}_${filters.community || ''}`
  }

  // 辅助函数：获取或创建列表状态
  const getOrCreateListState = (key: string): PostListState => {
    if (!lists.value[key]) {
      lists.value[key] = {
        ids: [],
        isLoading: false,
        hasMore: true,
        currentPage: 0,
        totalPages: 0,
        nextCursor: undefined,
      }
    }
    return lists.value[key]
  }

  // 计算属性：默认列表的帖子
  const posts = computed(() => {
    const key = getListKey({ sort: 'hot' })
    const listState = getOrCreateListState(key)
    return listState.ids.map(id => postsById[id]).filter((p): p is Post => !!p)
  })

  // 计算属性：当前帖子详情
  const currentPost = computed({
    get: () => currentPostId.value ? postsById[currentPostId.value] || null : null,
    set: (post) => {
      if (post) {
        postsById[post.id] = post
        currentPostId.value = post.id
      } else {
        currentPostId.value = null
      }
    }
  })

  const isLoading = computed(() => {
    const key = getListKey({ sort: 'hot' })
    return getOrCreateListState(key).isLoading
  })

  const hasMore = computed(() => {
    const key = getListKey({ sort: 'hot' })
    return getOrCreateListState(key).hasMore
  })

  /**
   * 批量更新帖子实体
   */
  const updateEntities = (newPosts: Post[]) => {
    newPosts.forEach(post => {
      const existing = postsById[post.id]
      if (existing) {
        postsById[post.id] = {
          ...existing,
          ...post,
          contentBlocks: existing.contentBlocks || post.contentBlocks,
          tags: existing.tags || post.tags
        }
      } else {
        postsById[post.id] = post
      }
    })
  }

  // 请求版本号，用于丢弃过期响应
  const fetchVersions = new Map<string, number>()

  /**
   * 获取帖子列表
   */
  const fetchPosts = async (filters: PostFilters = {}) => {
    const listKey = getListKey(filters)
    const listState = getOrCreateListState(listKey)

    // 递增版本号，后续响应回来时检查是否过期
    const version = (fetchVersions.get(listKey) || 0) + 1
    fetchVersions.set(listKey, version)

    try {
      listState.isLoading = true
      listState.currentPage = 1

      const params = convertFiltersToParams(filters)
      params.page = 1

      const response = filters.community
        ? await communityApi.getCommunityPosts(filters.community, params)
        : await postApi.getPosts(params)

      // 如果版本号已过期（有更新的请求发出），丢弃本次结果
      if (fetchVersions.get(listKey) !== version) return

      const newPosts = (response.data || []).map(convertPostListItemToEntity)

      // 1. 更新实体库
      updateEntities(newPosts)

      // 2. 更新列表ID引用
      listState.ids = newPosts.map(p => p.id)
      listState.hasMore = response.pagination?.has_next || false
      listState.totalPages = response.pagination?.total_pages || 0
      listState.nextCursor = response.pagination?.next_cursor

      storeLogger.info('Fetched posts', {
        metadata: {
          filters: filters,
          count: newPosts.length
        }
      })

    } catch (error) {
      // 仅当本次请求仍是最新时才处理错误
      if (fetchVersions.get(listKey) === version) {
        storeLogger.error('Fetch posts error', undefined, error)
        listState.ids = []
        listState.hasMore = false
      }
      throw error
    } finally {
      if (fetchVersions.get(listKey) === version) {
        listState.isLoading = false
      }
    }
  }

  /**
   * 加载更多帖子
   */
  const fetchMorePosts = async (filters: PostFilters = {}) => {
    const listKey = getListKey(filters)
    const listState = getOrCreateListState(listKey)

    if (!listState.hasMore || listState.isLoading) return

    const version = (fetchVersions.get(listKey) || 0) + 1
    fetchVersions.set(listKey, version)

    try {
      listState.isLoading = true
      const nextPage = listState.currentPage + 1
      const params = convertFiltersToParams(filters)
      params.page = nextPage
      if (listState.nextCursor) {
        params.cursor = listState.nextCursor
      }
    

      const response = filters.community
        ? await communityApi.getCommunityPosts(filters.community, params)
        : await postApi.getPosts(params)

      if (fetchVersions.get(listKey) !== version) return

      const newPosts = (response.data || []).map(convertPostListItemToEntity)

      // 1. 更新实体库
      updateEntities(newPosts)

      // 2. 追加ID到列表
      // 去重：防止ID重复
      const newIds = newPosts.map(p => p.id).filter(id => !listState.ids.includes(id))
      listState.ids.push(...newIds)

      listState.hasMore = response.pagination?.has_next || false
      listState.currentPage = nextPage
      listState.totalPages = response.pagination?.total_pages || 0
      listState.nextCursor = response.pagination?.next_cursor

      console.log('[PostStore] Fetched more posts', {
        count: newPosts.length,
        hasNext: listState.hasMore,
        nextCursor: listState.nextCursor
      })

    } catch (error) {
      if (fetchVersions.get(listKey) === version) {
        storeLogger.error('Fetch more posts error', undefined, error)
        // do not set hasMore = false, allow retry
      }
      throw error
    } finally {
      if (fetchVersions.get(listKey) === version) {
        listState.isLoading = false
      }
    }
  }

  /**
   * 获取单个帖子详情
   */
  const fetchPost = async (postId: number) => {
    try {
      storeLogger.info('Fetching post detail', { targetId: postId })

      const dto = await postApi.getPost(postId)
      const post = convertPostDetailToEntity(dto)

      // 更新实体库
      // 这里直接覆盖，因为详情页的数据是最全的
      postsById[post.id] = post
      currentPostId.value = post.id

    } catch (error) {
      storeLogger.error('Fetch post error', undefined, error)
      // 如果获取失败，尝试从缓存中恢复（如果存在）
      if (!postsById[postId]) {
        currentPostId.value = null
      }
      throw error
    }
  }

  /**
   * 通用更新方法：直接修改 postsById 中的对象
   * 这将自动触发所有使用该 Post 对象的组件更新
   */
  const updatePostEntity = (postId: number, updates: Partial<Post>) => {
    const post = postsById[postId]
    if (post) {
      Object.assign(post, updates)
    }
  }

  /**
   * 点赞帖子
   */
  const upvotePost = async (postId: number) => {
    try {
      const post = postsById[postId]
      if (!post) return

      let currentVote: UserVoteStatus = 'none'
      if (post.user_vote === 1) currentVote = 'upvote'
      else if (post.user_vote === -1) currentVote = 'downvote'

      // 保存原始状态用于回滚
      const originalScore = post.score
      const originalVote = post.user_vote

      const voteType = currentVote === 'upvote' ? 0 : 1

      // 乐观更新 UI
      let scoreChange = 0
      if (voteType === 1) { // 点赞
        scoreChange = (currentVote === 'downvote' ? 2 : 1)
        post.user_vote = 1
      } else { // 取消
        scoreChange = -1
        post.user_vote = 0
      }
      post.score += scoreChange
      post.vote_count = post.score

      try {
        const voteResponse = await votePost(postId, voteType as -1 | 0 | 1)
        // 使用服务器返回的准确数值
        updatePostEntity(postId, {
          score: voteResponse.score,
          vote_count: voteResponse.score,
          user_vote: voteResponse.user_vote,
        })
      } catch (error) {
        // 回滚到原始状态
        updatePostEntity(postId, {
          score: originalScore,
          vote_count: originalScore,
          user_vote: originalVote,
        })
        throw error
      }

    } catch (error) {
      storeLogger.error('Upvote error', undefined, error)
      throw error
    }
  }

  /**
   * 点踩帖子
   */
  const downvotePost = async (postId: number) => {
    try {
      const post = postsById[postId]
      if (!post) return

      let currentVote: UserVoteStatus = 'none'
      if (post.user_vote === 1) currentVote = 'upvote'
      else if (post.user_vote === -1) currentVote = 'downvote'

      // 保存原始状态用于回滚
      const originalScore = post.score
      const originalVote = post.user_vote

      const voteType = currentVote === 'downvote' ? 0 : -1

      // 乐观更新 UI
      let scoreChange = 0
      if (voteType === -1) { // 点踩
        scoreChange = (currentVote === 'upvote' ? -2 : -1)
        post.user_vote = -1
      } else { // 取消
        scoreChange = 1
        post.user_vote = 0
      }
      post.score += scoreChange
      post.vote_count = post.score

      try {
        const voteResponse = await votePost(postId, voteType as -1 | 0 | 1)
        updatePostEntity(postId, {
          score: voteResponse.score,
          vote_count: voteResponse.score,
          user_vote: voteResponse.user_vote,
        })
      } catch (error) {
        // 回滚到原始状态
        updatePostEntity(postId, {
          score: originalScore,
          vote_count: originalScore,
          user_vote: originalVote,
        })
        throw error
      }

    } catch (error) {
      storeLogger.error('Downvote error', undefined, error)
      throw error
    }
  }

  /**
   * 保存/取消保存帖子
   */
  const togglePostSave = async (postId: number) => {
    try {
      const post = postsById[postId]
      if (!post) return

      const originalSaved = post.is_saved

      // 乐观更新
      post.is_saved = !originalSaved

      try {
        if (originalSaved) {
          await unsavePost(postId)
        } else {
          await savePost(postId)
        }
      } catch (error) {
        // 回滚
        post.is_saved = originalSaved
        throw error
      }

      storeLogger.info('Toggle post save', {
        targetId: postId,
        metadata: { isSaved: !originalSaved }
      })

    } catch (error) {
      storeLogger.error('Save/unsave post error', undefined, error)
      throw error
    }
  }

  /**
   * 清空所有缓存
   */
  const clearPosts = () => {
    // 清空列表状态
    lists.value = {}
    // 不清空 postsById，因为可能还有组件引用，或者可以作为缓存保留
    // 但如果需要强制刷新，可以清空：
    // for (const key in postsById) delete postsById[key]
    currentPostId.value = null
    storeLogger.info('Cleared all post lists')
  }

  /**
   * 清空指定视图的缓存
   */
  const clearPostsForView = (sort: PostFilters['sort'], time_range?: PostFilters['time_range'], community?: string) => {
    const listKey = getListKey({ sort, time_range, community })
    if (lists.value[listKey]) {
      delete lists.value[listKey]
    }
  }

  /**
   * 获取指定视图的帖子列表
   */
  const getPostsForView = (sort: PostFilters['sort'], time_range?: PostFilters['time_range'], community?: string) => {
    const listKey = getListKey({ sort, time_range, community })
    const listState = getOrCreateListState(listKey)
    return listState.ids.map(id => postsById[id]).filter((p): p is Post => !!p)
  }

  /**
   * 获取指定视图的加载状态
   */
  const getLoadingForView = (sort: PostFilters['sort'], time_range?: PostFilters['time_range'], community?: string) => {
    const listKey = getListKey({ sort, time_range, community })
    return getOrCreateListState(listKey).isLoading
  }

  /**
   * 获取指定视图是否还有更多数据
   */
  const getHasMoreForView = (sort: PostFilters['sort'], time_range?: PostFilters['time_range'], community?: string) => {
    const listKey = getListKey({ sort, time_range, community })
    return getOrCreateListState(listKey).hasMore
  }

  return {
    // State
    postsById,
    currentPost,

    // Getters (Computed)
    posts,
    isLoading,
    hasMore,

    // Actions
    fetchPosts,
    fetchMorePosts,
    fetchPost,
    upvotePost,
    downvotePost,
    togglePostSave,
    clearPosts,
    clearPostsForView,
    getPostsForView,
    getLoadingForView,
    getHasMoreForView,
  }
})
