/**
 * 社区相关API
 * 包含社区的CRUD操作、订阅等接口
 */

import apiClient from './client'
import type {
  CommunityDTO,
  CreateCommunityRequest,
  UpdateCommunityRequest,
  CommunitySubscriptionResponse,
  SubscribeCommunityRequest,
  UpdateSubscriptionSettingsRequest,
  SubscriptionStatsResponse,
  CommunityListParams,
  ApiResponse,
  PaginatedResponse,
  PaginationParams,
  PostListParams,
  PostListItemDTO,
  UserDTO,
} from '@/types/api'

// =================== 社区CRUD ===================

/**
 * 获取社区列表
 * @param params 查询参数(分页、排序、搜索等)
 * @returns 社区列表(带分页信息)
 */
export async function getCommunities(params?: CommunityListParams) {
  const response = await apiClient.get<PaginatedResponse<CommunityDTO[]>>('/communities', { params })
  return response.data
}

/**
 * 获取社区详情
 * @param name 社区名称(URL标识符)
 * @returns 社区详情
 */
export async function getCommunity(name: string): Promise<CommunityDTO> {
  const response = await apiClient.get<ApiResponse<CommunityDTO>>(`/communities/${name}`)
  if (!response.data.data) {
    throw new Error(`获取社区失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 创建社区
 * @param data 创建社区的数据
 * @returns 创建的社区
 */
export async function createCommunity(data: CreateCommunityRequest): Promise<CommunityDTO> {
  const response = await apiClient.post<ApiResponse<CommunityDTO>>('/communities', data)
  if (!response.data.data) {
    throw new Error(`创建社区失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 更新社区
 * @param name 社区名称
 * @param data 更新的数据
 * @returns 更新后的社区
 */
export async function updateCommunity(name: string, data: UpdateCommunityRequest): Promise<CommunityDTO> {
  const response = await apiClient.put<ApiResponse<CommunityDTO>>(`/communities/${name}`, data)
  if (!response.data.data) {
    throw new Error(`更新社区失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 删除社区
 * @param name 社区名称
 */
export async function deleteCommunity(name: string): Promise<void> {
  await apiClient.delete(`/communities/${name}`)
}

/**
 * 获取社区的帖子列表
 * @param name 社区名称
 * @param params 查询参数(分页、排序等)
 * @returns 帖子列表(带分页信息)
 */
export async function getCommunityPosts(name: string, params?: PostListParams) {
  const response = await apiClient.get<PaginatedResponse<PostListItemDTO[]>>(`/communities/${name}/posts`, { params })
  return response.data
}

// =================== 社区订阅 ===================

/**
 * 订阅社区
 * @param name 社区名称
 * @param data 订阅选项(可选)
 */
export async function subscribeCommunity(name: string, data?: SubscribeCommunityRequest): Promise<void> {
  await apiClient.post(`/communities/${name}/subscribe`, data || {})
}

/**
 * 取消订阅社区
 * @param name 社区名称
 */
export async function unsubscribeCommunity(name: string): Promise<void> {
  await apiClient.delete(`/communities/${name}/unsubscribe`)
}

/**
 * 检查是否已订阅社区
 * @param name 社区名称
 * @returns 订阅状态
 */
export async function checkSubscription(name: string): Promise<CommunitySubscriptionResponse> {
  const response = await apiClient.get<ApiResponse<CommunitySubscriptionResponse>>(`/communities/${name}/subscription`)
  if (!response.data.data) {
    throw new Error(`获取订阅状态失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 更新订阅设置
 * @param name 社区名称
 * @param data 订阅设置
 */
export async function updateSubscriptionSettings(name: string, data: UpdateSubscriptionSettingsRequest): Promise<void> {
  await apiClient.put(`/communities/${name}/subscription/settings`, data)
}

/**
 * 获取社区订阅统计
 * @param name 社区名称
 * @returns 订阅统计数据
 */
export async function getSubscriptionStats(name: string): Promise<SubscriptionStatsResponse> {
  const response = await apiClient.get<ApiResponse<SubscriptionStatsResponse>>(`/communities/${name}/subscription/stats`)
  if (!response.data.data) {
    throw new Error(`获取订阅统计失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 获取社区订阅者列表
 * @param name 社区名称
 * @param params 分页参数
 * @returns 订阅者列表(带分页信息)
 */
export async function getSubscribers(name: string, params?: PaginationParams): Promise<PaginatedResponse<UserDTO[]>> {
  const response = await apiClient.get<PaginatedResponse<UserDTO[]>>(`/communities/${name}/subscribers`, { params })
  return response.data
}
