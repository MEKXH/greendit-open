/**
 * 管理后台API调用函数
 * 处理所有与管理后台相关的API请求
 */

import apiClient from './client'
import type { ApiResponse, PaginatedResponse, CommunityDTO } from '@/types/api'

// =================== 类型定义 ===================

/** 管理后台统计数据 */
export interface AdminStats {
  total_users: number
  total_communities: number
  total_posts: number
  total_comments: number
  today_posts: number
  today_users: number
}

/** 机器人统计数据 */
export interface BotStats {
  total_calls: number
  total_tokens: number
  avg_response_time: number
  active_bots: number
}

// =================== API函数 ===================

/** 获取管理后台统计数据 */
export async function getAdminStats(): Promise<AdminStats> {
  const response = await apiClient.get<ApiResponse<AdminStats>>('/admin/stats')
  if (!response.data.data) throw new Error('获取管理统计失败')
  return response.data.data
}

/** 获取所有社区列表（管理员） */
export async function getAdminCommunities(params?: {
  page?: number
  page_size?: number
}): Promise<PaginatedResponse<CommunityDTO[]>> {
  const response = await apiClient.get<PaginatedResponse<CommunityDTO[]>>(
    '/admin/communities',
    { params },
  )
  return response.data
}

/** 获取机器人统计数据 */
export async function getBotStats(): Promise<BotStats> {
  const response = await apiClient.get<ApiResponse<BotStats>>('/bots/stats')
  if (!response.data.data) throw new Error('获取机器人统计失败')
  return response.data.data
}
