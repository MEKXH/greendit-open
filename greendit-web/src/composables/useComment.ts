/**
 * 评论相关的组合式函数
 * 处理评论的获取、创建、更新、删除、投票等功能
 * 包含防重复提交机制和请求取消
 */

import { ref } from 'vue'
import * as commentApi from '@/api/comment'
import type { Comment } from '@/types/entities'
import type {
  CommentDTO,
  CreateCommentRequest,
  UpdateCommentRequest,
  CommentListParams,
} from '@/types/api'
import { preventConcurrentExecution } from '@/utils/debounce'
import { useCancellableRequest, isRequestCancelled } from '@/utils/requestCancellation'

/**
 * 将评论DTO转换为前端Comment实体
 */
function convertCommentDTOToEntity(dto: CommentDTO): Comment {
  // 转换 user_vote 字符串类型为数字类型
  let userVote = 0
  if (typeof dto.user_vote === 'string') {
    if (dto.user_vote === 'upvote') {
      userVote = 1
    } else if (dto.user_vote === 'downvote') {
      userVote = -1
    }
  } else if (typeof dto.user_vote === 'number') {
    userVote = dto.user_vote
  }

  return {
    id: dto.id,
    content: dto.content,
    user: dto.user ? {
      id: dto.user.id,
      username: dto.user.username,
      avatar: dto.user.avatar,
      karma: dto.user.karma,
    } : {
      id: dto.user_id,
      username: 'Unknown',
      karma: 0,
    },
    post_id: dto.post_id,
    parent_id: dto.parent_id,
    created_at: dto.created_at,
    updated_at: dto.updated_at,
    score: dto.score,
    depth: dto.depth,
    upvotes: dto.upvotes,
    downvotes: dto.downvotes,
    children_count: dto.children_count,
    vote_count: dto.score,
    user_vote: userVote,
    is_edited: dto.is_edited,
    is_deleted: dto.is_deleted,
    children: dto.children?.map(convertCommentDTOToEntity),
    replies: dto.children?.map(convertCommentDTOToEntity),
  }
}

/**
 * 评论列表相关功能（带请求取消）
 */
export function useCommentList(postId: number) {
  const comments = ref<Comment[]>([])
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
   * 获取评论列表
   */
  const fetchComments = async (params?: CommentListParams) => {
    // 取消之前的请求
    cancel('fetch-comments')

    isLoading.value = true
    error.value = null
    try {
      const response = await commentApi.getPostComments(postId, params)
      comments.value = (response.data || []).map(convertCommentDTOToEntity)
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      // 如果是请求取消，不设置错误
      if (!isRequestCancelled(err)) {
        error.value = err.message || 'Failed to fetch comments'
        throw err
      }
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 加载更多评论
   */
  const loadMore = async (params?: CommentListParams) => {
    if (!pagination.value.has_next || isLoading.value) return

    const nextPage = pagination.value.page + 1
    isLoading.value = true
    error.value = null
    try {
      const response = await commentApi.getPostComments(postId, { ...params, page: nextPage })
      const newComments = (response.data || []).map(convertCommentDTOToEntity)
      comments.value.push(...newComments)
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      // 如果是请求取消，不设置错误
      if (!isRequestCancelled(err)) {
        error.value = err.message || 'Failed to load more comments'
        throw err
      }
    } finally {
      isLoading.value = false
    }
  }

  return {
    comments,
    isLoading,
    error,
    pagination,
    fetchComments,
    loadMore,
    // 暴露取消方法
    cancelRequests: () => cancel('fetch-comments'),
  }
}

/**
 * 单个评论相关功能
 * 包含防重复提交机制
 */
export function useComment() {
  const isSubmitting = ref(false)
  const error = ref<string | null>(null)

  // 包装 API 调用以防止并发执行
  const createCommentWithConcurrencyControl = preventConcurrentExecution(
    async (postId: number, data: CreateCommentRequest) => {
      return await commentApi.createComment(postId, data)
    }
  )

  const updateCommentWithConcurrencyControl = preventConcurrentExecution(
    async (commentId: number, data: UpdateCommentRequest) => {
      return await commentApi.updateComment(commentId, data)
    }
  )

  const deleteCommentWithConcurrencyControl = preventConcurrentExecution(
    async (commentId: number) => {
      return await commentApi.deleteComment(commentId)
    }
  )

  /**
   * 创建评论（防重复提交）
   */
  const createComment = async (postId: number, data: CreateCommentRequest) => {
    // 如果正在提交，直接返回
    if (isSubmitting.value) {
      console.warn('Comment creation is already in progress')
      return null
    }

    isSubmitting.value = true
    error.value = null
    try {
      const commentDTO = await createCommentWithConcurrencyControl(postId, data)
      return convertCommentDTOToEntity(commentDTO)
    } catch (err: any) {
      error.value = err.message || 'Failed to create comment'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  /**
   * 更新评论（防重复提交）
   */
  const updateComment = async (commentId: number, data: UpdateCommentRequest) => {
    // 如果正在提交，直接返回
    if (isSubmitting.value) {
      console.warn('Comment update is already in progress')
      return null
    }

    isSubmitting.value = true
    error.value = null
    try {
      const commentDTO = await updateCommentWithConcurrencyControl(commentId, data)
      return convertCommentDTOToEntity(commentDTO)
    } catch (err: any) {
      error.value = err.message || 'Failed to update comment'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  /**
   * 删除评论（防重复提交）
   */
  const deleteComment = async (commentId: number) => {
    // 如果正在删除，直接返回
    if (isSubmitting.value) {
      console.warn('Comment deletion is already in progress')
      return
    }

    isSubmitting.value = true
    error.value = null
    try {
      await deleteCommentWithConcurrencyControl(commentId)
    } catch (err: any) {
      error.value = err.message || 'Failed to delete comment'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  return {
    isSubmitting,
    error,
    createComment,
    updateComment,
    deleteComment,
  }
}

/**
 * 评论投票相关功能
 */
export function useCommentVote() {
  const isVoting = ref(false)
  const error = ref<string | null>(null)

  /**
   * 对评论投票
   * @param commentId 评论ID
   * @param voteType 投票类型: 1=赞, -1=踩, 0=取消
   */
  const vote = async (commentId: number, voteType: -1 | 0 | 1) => {
    isVoting.value = true
    error.value = null
    try {
      const result = await commentApi.voteComment(commentId, voteType)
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
  const upvote = async (commentId: number, currentVote?: number) => {
    // 如果已经是点赞,则取消投票,否则点赞
    const voteType = currentVote === 1 ? 0 : 1
    return vote(commentId, voteType as -1 | 0 | 1)
  }

  /**
   * 点踩
   */
  const downvote = async (commentId: number, currentVote?: number) => {
    // 如果已经是点踩,则取消投票,否则点踩
    const voteType = currentVote === -1 ? 0 : -1
    return vote(commentId, voteType as -1 | 0 | 1)
  }

  return {
    isVoting,
    error,
    vote,
    upvote,
    downvote,
  }
}
