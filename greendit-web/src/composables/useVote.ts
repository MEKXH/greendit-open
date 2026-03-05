/**
 * 投票组合式函数
 * 提供帖子和评论的投票功能
 * 包含防并发机制，防止重复请求
 */

import { ref } from 'vue'
import { votePost } from '@/api/post'
import { voteComment } from '@/api/comment'
import type { VoteResponseDTO } from '@/types/api'
import { apiLogger } from '@/utils/logger'
import { preventConcurrentExecutionByKey } from '@/utils/debounce'

/**
 * 帖子投票组合式函数
 * 使用防并发机制，确保同一帖子同一时间只有一个投票请求
 */
export function usePostVote() {
  const isVoting = ref(false)
  const error = ref<string | null>(null)

  // 用于跟踪每个帖子的投票状态
  const votingPostIds = ref(new Set<number>())

  /**
   * 包装的投票函数，带防并发控制
   */
  const votePostWithConcurrencyControl = preventConcurrentExecutionByKey(
    async (postId: number, voteType: -1 | 0 | 1): Promise<VoteResponseDTO> => {
      return await votePost(postId, voteType)
    },
    (postId) => `post-${postId}`
  )

  /**
   * 点赞帖子
   */
  const upvote = async (postId: number): Promise<VoteResponseDTO | null> => {
    // 如果该帖子正在投票中，直接返回
    if (votingPostIds.value.has(postId)) {
      apiLogger.warn('Post is already being voted', { targetId: postId, action: 'post_upvote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingPostIds.value.add(postId)
      error.value = null

      const result = await votePostWithConcurrencyControl(postId, 1)

      apiLogger.info('Post upvote success', { targetId: postId, action: 'post_upvote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Post upvote cancelled', { targetId: postId, action: 'post_upvote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '点赞失败'
      apiLogger.error('Post upvote error', { targetId: postId, action: 'post_upvote_error' }, err)
      throw err
    } finally {
      votingPostIds.value.delete(postId)
      isVoting.value = votingPostIds.value.size > 0
    }
  }

  /**
   * 点踩帖子
   */
  const downvote = async (postId: number): Promise<VoteResponseDTO | null> => {
    // 如果该帖子正在投票中，直接返回
    if (votingPostIds.value.has(postId)) {
      apiLogger.warn('Post is already being voted', { targetId: postId, action: 'post_downvote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingPostIds.value.add(postId)
      error.value = null

      const result = await votePostWithConcurrencyControl(postId, -1)

      apiLogger.info('Post downvote success', { targetId: postId, action: 'post_downvote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Post downvote cancelled', { targetId: postId, action: 'post_downvote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '点踩失败'
      apiLogger.error('Post downvote error', { targetId: postId, action: 'post_downvote_error' }, err)
      throw err
    } finally {
      votingPostIds.value.delete(postId)
      isVoting.value = votingPostIds.value.size > 0
    }
  }

  /**
   * 取消投票
   */
  const cancelVote = async (postId: number): Promise<VoteResponseDTO | null> => {
    // 如果该帖子正在投票中，直接返回
    if (votingPostIds.value.has(postId)) {
      apiLogger.warn('Post is already being voted', { targetId: postId, action: 'post_cancel_vote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingPostIds.value.add(postId)
      error.value = null

      const result = await votePostWithConcurrencyControl(postId, 0)

      apiLogger.info('Post vote cancelled', { targetId: postId, action: 'post_cancel_vote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Post cancel vote cancelled', { targetId: postId, action: 'post_cancel_vote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '取消投票失败'
      apiLogger.error('Post cancel vote error', { targetId: postId, action: 'post_cancel_vote_error' }, err)
      throw err
    } finally {
      votingPostIds.value.delete(postId)
      isVoting.value = votingPostIds.value.size > 0
    }
  }

  return {
    isVoting,
    error,
    upvote,
    downvote,
    cancelVote,
  }
}

/**
 * 评论投票组合式函数
 * 使用防并发机制，确保同一评论同一时间只有一个投票请求
 */
export function useCommentVote() {
  const isVoting = ref(false)
  const error = ref<string | null>(null)

  // 用于跟踪每个评论的投票状态
  const votingCommentIds = ref(new Set<number>())

  /**
   * 包装的投票函数，带防并发控制
   */
  const voteCommentWithConcurrencyControl = preventConcurrentExecutionByKey(
    async (commentId: number, voteType: -1 | 0 | 1): Promise<VoteResponseDTO> => {
      return await voteComment(commentId, voteType)
    },
    (commentId) => `comment-${commentId}`
  )

  /**
   * 点赞评论
   */
  const upvote = async (commentId: number): Promise<VoteResponseDTO | null> => {
    // 如果该评论正在投票中，直接返回
    if (votingCommentIds.value.has(commentId)) {
      apiLogger.warn('Comment is already being voted', { targetId: commentId, action: 'comment_upvote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingCommentIds.value.add(commentId)
      error.value = null

      const result = await voteCommentWithConcurrencyControl(commentId, 1)

      apiLogger.info('Comment upvote success', { targetId: commentId, action: 'comment_upvote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Comment upvote cancelled', { targetId: commentId, action: 'comment_upvote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '点赞失败'
      apiLogger.error('Comment upvote error', { targetId: commentId, action: 'comment_upvote_error' }, err)
      throw err
    } finally {
      votingCommentIds.value.delete(commentId)
      isVoting.value = votingCommentIds.value.size > 0
    }
  }

  /**
   * 点踩评论
   */
  const downvote = async (commentId: number): Promise<VoteResponseDTO | null> => {
    // 如果该评论正在投票中，直接返回
    if (votingCommentIds.value.has(commentId)) {
      apiLogger.warn('Comment is already being voted', { targetId: commentId, action: 'comment_downvote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingCommentIds.value.add(commentId)
      error.value = null

      const result = await voteCommentWithConcurrencyControl(commentId, -1)

      apiLogger.info('Comment downvote success', { targetId: commentId, action: 'comment_downvote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Comment downvote cancelled', { targetId: commentId, action: 'comment_downvote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '点踩失败'
      apiLogger.error('Comment downvote error', { targetId: commentId, action: 'comment_downvote_error' }, err)
      throw err
    } finally {
      votingCommentIds.value.delete(commentId)
      isVoting.value = votingCommentIds.value.size > 0
    }
  }

  /**
   * 取消投票
   */
  const cancelVote = async (commentId: number): Promise<VoteResponseDTO | null> => {
    // 如果该评论正在投票中，直接返回
    if (votingCommentIds.value.has(commentId)) {
      apiLogger.warn('Comment is already being voted', { targetId: commentId, action: 'comment_cancel_vote_blocked' })
      return null
    }

    try {
      isVoting.value = true
      votingCommentIds.value.add(commentId)
      error.value = null

      const result = await voteCommentWithConcurrencyControl(commentId, 0)

      apiLogger.info('Comment vote cancelled', { targetId: commentId, action: 'comment_cancel_vote' }, result)
      return result
    } catch (err: any) {
      // 如果是被取消的请求，不算作错误
      if (err.message === 'Debounced: Request cancelled') {
        apiLogger.info('Comment cancel vote cancelled', { targetId: commentId, action: 'comment_cancel_vote_cancelled' })
        return null
      }

      error.value = err.response?.data?.message || err.message || '取消投票失败'
      apiLogger.error('Comment cancel vote error', { targetId: commentId, action: 'comment_cancel_vote_error' }, err)
      throw err
    } finally {
      votingCommentIds.value.delete(commentId)
      isVoting.value = votingCommentIds.value.size > 0
    }
  }

  return {
    isVoting,
    error,
    upvote,
    downvote,
    cancelVote,
  }
}
