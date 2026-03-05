/**
 * 帖子相关的组合式函数
 * 处理帖子的获取、创建、更新、删除、投票等功能
 * 包含防重复提交机制和请求取消
 */

import { ref } from 'vue'
import * as postApi from '@/api/post'
import type {
  PostListItemDTO,
  PostDetailDTO,
  CreatePostRequest,
  UpdatePostRequest,
  PostListParams,
} from '@/types/api'
import { preventConcurrentExecution } from '@/utils/debounce'
import { useCancellableRequest, isRequestCancelled } from '@/utils/requestCancellation'

/**
 * 帖子列表相关功能（带请求取消）
 */
export function usePostList() {
  const posts = ref<PostListItemDTO[]>([])
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const pagination = ref({
    page: 1,
    page_size: 20,
    total: 0,
    total_pages: 0,
    has_next: false,
    has_prev: false,
  })

  // 请求取消管理
  const { cancel } = useCancellableRequest()

  /**
   * 获取帖子列表
   */
  const fetchPosts = async (params?: PostListParams) => {
    // 取消之前的请求
    cancel('fetch-posts')

    isLoading.value = true
    error.value = null
    try {
      const response = await postApi.getPosts(params)
      posts.value = response.data || []
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      // 如果是请求取消，不设置错误
      if (!isRequestCancelled(err)) {
        error.value = err.message || 'Failed to fetch posts'
        throw err
      }
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 加载更多帖子
   */
  const loadMore = async (params?: PostListParams) => {
    if (!pagination.value.has_next || isLoading.value) return

    const nextPage = pagination.value.page + 1
    isLoading.value = true
    error.value = null
    try {
      const response = await postApi.getPosts({ ...params, page: nextPage })
      posts.value.push(...(response.data || []))
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      // 如果是请求取消，不设置错误
      if (!isRequestCancelled(err)) {
        error.value = err.message || 'Failed to load more posts'
        throw err
      }
    } finally {
      isLoading.value = false
    }
  }

  return {
    posts,
    isLoading,
    error,
    pagination,
    fetchPosts,
    loadMore,
    // 暴露取消方法
    cancelRequests: () => cancel('fetch-posts'),
  }
}

/**
 * 单个帖子相关功能
 * 包含防重复提交机制
 */
export function usePost() {
  const post = ref<PostDetailDTO | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  // 包装 API 调用以防止并发执行
  const createPostWithConcurrencyControl = preventConcurrentExecution(
    async (data: CreatePostRequest) => {
      return await postApi.createPost(data)
    }
  )

  const updatePostWithConcurrencyControl = preventConcurrentExecution(
    async (id: number, data: UpdatePostRequest) => {
      return await postApi.updatePost(id, data)
    }
  )

  const deletePostWithConcurrencyControl = preventConcurrentExecution(
    async (id: number) => {
      return await postApi.deletePost(id)
    }
  )

  /**
   * 获取帖子详情
   */
  const fetchPost = async (id: number) => {
    isLoading.value = true
    error.value = null
    try {
      post.value = await postApi.getPost(id)
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 创建帖子（防重复提交）
   */
  const createPost = async (data: CreatePostRequest) => {
    // 如果正在提交，直接返回
    if (isLoading.value) {
      console.warn('Post creation is already in progress')
      return null
    }

    isLoading.value = true
    error.value = null
    try {
      post.value = await createPostWithConcurrencyControl(data)
      return post.value
    } catch (err: any) {
      error.value = err.message || 'Failed to create post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 更新帖子（防重复提交）
   */
  const updatePost = async (id: number, data: UpdatePostRequest) => {
    // 如果正在提交，直接返回
    if (isLoading.value) {
      console.warn('Post update is already in progress')
      return null
    }

    isLoading.value = true
    error.value = null
    try {
      post.value = await updatePostWithConcurrencyControl(id, data)
      return post.value
    } catch (err: any) {
      error.value = err.message || 'Failed to update post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 删除帖子（防重复提交）
   */
  const deletePost = async (id: number) => {
    // 如果正在删除，直接返回
    if (isLoading.value) {
      console.warn('Post deletion is already in progress')
      return
    }

    isLoading.value = true
    error.value = null
    try {
      await deletePostWithConcurrencyControl(id)
      post.value = null
    } catch (err: any) {
      error.value = err.message || 'Failed to delete post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  return {
    post,
    isLoading,
    error,
    fetchPost,
    createPost,
    updatePost,
    deletePost,
  }
}

/**
 * 帖子投票相关功能
 */
export function usePostVote() {
  const isVoting = ref(false)
  const error = ref<string | null>(null)

  /**
   * 对帖子投票
   * @param id 帖子ID
   * @param voteType 投票类型: 1=赞, -1=踩, 0=取消
   */
  const vote = async (id: number, voteType: -1 | 0 | 1) => {
    isVoting.value = true
    error.value = null
    try {
      const result = await postApi.votePost(id, voteType)
      return result
    } catch (err: any) {
      error.value = err.message || 'Failed to vote'
      throw err
    } finally {
      isVoting.value = false
    }
  }

  /**
   * 点赞
   */
  const upvote = async (id: number, currentVote?: string) => {
    // 如果已经是upvote,则取消投票,否则投赞成票
    const voteType = currentVote === 'upvote' ? 0 : 1
    return vote(id, voteType as -1 | 0 | 1)
  }

  /**
   * 点踩
   */
  const downvote = async (id: number, currentVote?: string) => {
    // 如果已经是downvote,则取消投票,否则投反对票
    const voteType = currentVote === 'downvote' ? 0 : -1
    return vote(id, voteType as -1 | 0 | 1)
  }

  return {
    isVoting,
    error,
    vote,
    upvote,
    downvote,
  }
}
