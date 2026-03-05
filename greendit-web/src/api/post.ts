/**
  * 帖子相关API
  * 包含帖子的CRUD操作、投票等接口
  */

import apiClient from './client'
import type {
  PostListItemDTO,
  PostDetailDTO,
  CreatePostRequest,
  UpdatePostRequest,
  VoteRequest,
  VoteResponseDTO,
  PostListParams,
  ApiResponse,
  PaginatedResponse,
} from '@/types/api'

// =================== 帖子CRUD ===================

/**
 * 获取帖子列表
 * @param params 查询参数(分页、排序等)
 * @returns 帖子列表(带分页信息)
 */
export async function getPosts(params?: PostListParams) {
  const response = await apiClient.get<PaginatedResponse<PostListItemDTO[]>>('/posts', { params })
  return response.data
}

/**
 * 获取帖子详情
 * @param id 帖子ID
 * @returns 帖子详情
 */
export async function getPost(id: number): Promise<PostDetailDTO> {
  const response = await apiClient.get<ApiResponse<PostDetailDTO>>(`/posts/${id}`)
  if (!response.data.data) {
    throw new Error(`获取帖子失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 创建帖子
 * @param data 创建帖子的数据
 * @returns 创建的帖子详情
 */
export async function createPost(data: CreatePostRequest): Promise<PostDetailDTO> {
  const response = await apiClient.post<ApiResponse<PostDetailDTO>>('/posts', data)
  if (!response.data.data) {
    throw new Error(`创建帖子失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 更新帖子
 * @param id 帖子ID
 * @param data 更新的数据
 * @returns 更新后的帖子详情
 */
export async function updatePost(id: number, data: UpdatePostRequest): Promise<PostDetailDTO> {
  const response = await apiClient.put<ApiResponse<PostDetailDTO>>(`/posts/${id}`, data)
  if (!response.data.data) {
    throw new Error(`更新帖子失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 删除帖子
 * @param id 帖子ID
 */
export async function deletePost(id: number): Promise<void> {
  await apiClient.delete(`/posts/${id}`)
}

// =================== 帖子投票 ===================

/**
 * 对帖子投票
 * @param id 帖子ID
 * @param voteType 投票类型: 1=赞, -1=踩, 0=取消
 * @returns 投票结果
 */
export async function votePost(id: number, voteType: -1 | 0 | 1): Promise<VoteResponseDTO> {
  const response = await apiClient.post<ApiResponse<VoteResponseDTO>>(`/posts/${id}/vote`, {
    vote_type: voteType,
  } as VoteRequest)

  if (!response.data.data) {
    throw new Error(`投票失败：服务器响应数据为空 (状态码: ${response.status})`)
  }

  return response.data.data
}
