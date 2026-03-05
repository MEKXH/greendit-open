/**
 * Tags API 相关接口
 */

import apiClient from './client'
import type { Tag, CreateTagRequest, UpdateTagRequest, PaginatedResponse, ApiResponse } from '@/types/api'

export interface SearchTagsParams {
  q?: string // 搜索关键词
  page?: number
  limit?: number
}

export interface GetPopularTagsParams {
  limit?: number
}

export interface GetTagsByPostParams {
  post_id: number
}

/**
 * 获取所有标签（分页）
 * TODO: 后端暂无 /tags 列表接口，仅有搜索和热门
 */
export async function getTags(params?: SearchTagsParams): Promise<PaginatedResponse<Tag[]>> {
  if (params?.q) {
    return searchTags(params)
  }
  // 无搜索关键词时获取热门标签作为默认列表
  const response = await apiClient.get<ApiResponse<Tag[]>>('/tags/popular', { params: { limit: params?.limit || 20 } })
  return {
    code: response.data?.code ?? 200,
    message: response.data?.message ?? 'success',
    data: response.data?.data ?? [],
    pagination: { page: 1, page_size: params?.limit || 20, total: 0, total_pages: 0, has_next: false, has_prev: false }
  }
}

/**
 * 根据ID获取标签详情
 */
export async function getTagById(id: number): Promise<Tag> {
  const response = await apiClient.get<ApiResponse<Tag>>(`/tags/${id}`)
  if (!response.data.data) {
    throw new Error('获取标签详情失败：服务器响应数据为空')
  }
  return response.data.data
}

/**
 * 创建新标签
 */
export async function createTag(data: CreateTagRequest): Promise<ApiResponse<Tag>> {
  const response = await apiClient.post<ApiResponse<Tag>>('/tags', data)
  return response.data
}

/**
 * 更新标签信息
 */
export async function updateTag(id: number, data: UpdateTagRequest): Promise<ApiResponse<Tag>> {
  const response = await apiClient.put<ApiResponse<Tag>>(`/tags/${id}`, data)
  return response.data
}

/**
 * 删除标签
 */
export async function deleteTag(id: number): Promise<ApiResponse<void>> {
  const response = await apiClient.delete<ApiResponse<void>>(`/tags/${id}`)
  return response.data
}

/**
 * 搜索标签
 */
export async function searchTags(params: SearchTagsParams): Promise<PaginatedResponse<Tag[]>> {
  const response = await apiClient.get<PaginatedResponse<Tag[]>>('/tags/search', { params })
  return response.data
}

/**
 * 获取热门标签
 */
export async function getPopularTags(params?: GetPopularTagsParams): Promise<ApiResponse<Tag[]>> {
  const response = await apiClient.get<ApiResponse<Tag[]>>('/tags/popular', { params })
  return response.data
}

/**
 * 获取指定帖子的所有标签
 */
export async function getTagsByPostId(params: GetTagsByPostParams): Promise<ApiResponse<Tag[]>> {
  const response = await apiClient.get<ApiResponse<Tag[]>>(`/posts/${params.post_id}/tags`)
  return response.data
}
