/**
 * 评论相关API
 * 包含评论的CRUD操作、投票等接口
 */

import apiClient from './client'
import type {
  CommentDTO,
  CreateCommentRequest,
  UpdateCommentRequest,
  VoteResponseDTO,
  CommentListParams,
  ApiResponse,
  PaginatedResponse,
} from '@/types/api'

// =================== 评论CRUD ===================

/**
 * 获取帖子的评论列表
 * @param postId 帖子ID
 * @param params 查询参数(分页、排序等)
 * @returns 评论列表(带分页信息)
 */
export async function getPostComments(postId: number, params?: CommentListParams) {
  const response = await apiClient.get<PaginatedResponse<CommentDTO[]>>(`/posts/${postId}/comments`, { params })
  return response.data
}

/**
 * 创建评论
 * @param postId 帖子ID
 * @param data 创建评论的数据
 * @returns 创建的评论
 */
export async function createComment(postId: number, data: CreateCommentRequest): Promise<CommentDTO> {
  const response = await apiClient.post<ApiResponse<CommentDTO>>(`/posts/${postId}/comments`, data)
  if (!response.data.data) {
    throw new Error(`创建评论失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 更新评论
 * @param commentId 评论ID
 * @param data 更新的数据
 * @returns 更新后的评论
 */
export async function updateComment(commentId: number, data: UpdateCommentRequest): Promise<CommentDTO> {
  const response = await apiClient.put<ApiResponse<CommentDTO>>(`/comments/${commentId}`, data)
  if (!response.data.data) {
    throw new Error(`更新评论失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 删除评论
 * @param commentId 评论ID
 */
export async function deleteComment(commentId: number): Promise<void> {
  await apiClient.delete(`/comments/${commentId}`)
}

// =================== 评论投票 ===================

/**
 * 对评论投票
 * @param commentId 评论ID
 * @param voteType 投票类型: 1=赞, -1=踩, 0=取消
 * @returns 投票结果
 */
export async function voteComment(commentId: number, voteType: -1 | 0 | 1): Promise<VoteResponseDTO> {
  const response = await apiClient.post<ApiResponse<VoteResponseDTO>>(`/comments/${commentId}/vote`, {
    vote_type: voteType,
  })

  if (!response.data.data) {
    throw new Error(`评论投票失败：服务器响应数据为空 (状态码: ${response.status})`)
  }

  return response.data.data
}
