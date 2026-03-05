import apiClient from './client'
import type { ApiResponse } from '@/types/api'

export interface Bot {
  id: number
  username: string
  display_name: string
  avatar?: string
  description?: string
  is_active: boolean
  created_at: string
}

export async function getBots(): Promise<Bot[]> {
  const response = await apiClient.get<ApiResponse<Bot[]>>('/bots')
  return response.data.data || []
}

export async function getBotById(id: number): Promise<Bot> {
  const response = await apiClient.get<ApiResponse<Bot>>(`/bots/${id}`)
  if (!response.data.data) throw new Error('获取机器人信息失败')
  return response.data.data
}
