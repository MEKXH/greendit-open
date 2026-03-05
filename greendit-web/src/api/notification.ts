/**
 * 通知API调用函数
 * 处理所有与通知相关的API请求
 */

import type {
  ApiResponse,
  PaginatedResponse,
  NotificationResponse,
  NotificationListParams,
  BulkOperationRequest,
  BroadcastNotificationRequest,
  NotificationSettingsRequest,
  NotificationStatsResponse,
  UnreadCountResponse,
  NotificationSettingsResponse
} from '@/types/api'

import apiClient from './client'

/**
 * 获取通知列表
 */
export async function getNotifications(params?: NotificationListParams): Promise<PaginatedResponse<NotificationResponse[]>> {
  const response = await apiClient.get<PaginatedResponse<NotificationResponse[]>>('/notifications', { params })
  return response.data
}

/**
 * 获取通知详情
 */
export async function getNotification(id: number): Promise<NotificationResponse> {
  const response = await apiClient.get<ApiResponse<NotificationResponse>>(`/notifications/${id}`)
  if (!response.data.data) {
    throw new Error(`获取通知详情失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 标记通知为已读
 */
export async function markNotificationAsRead(id: number): Promise<ApiResponse<null>> {
  const response = await apiClient.put<ApiResponse<null>>(`/notifications/${id}/read`)
  return response.data
}

/**
 * 标记所有通知为已读
 */
export async function markAllNotificationsAsRead(): Promise<ApiResponse<null>> {
  const response = await apiClient.post<ApiResponse<null>>('/notifications/read-all')
  return response.data
}

/**
 * 删除通知
 */
export async function deleteNotification(id: number): Promise<ApiResponse<null>> {
  const response = await apiClient.delete<ApiResponse<null>>(`/notifications/${id}`)
  return response.data
}

/**
 * 获取未读通知数量
 */
export async function getUnreadCount(): Promise<UnreadCountResponse> {
  const response = await apiClient.get<ApiResponse<UnreadCountResponse>>('/notifications/unread/count')
  if (!response.data.data) {
    throw new Error(`获取未读数量失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 批量标记为已读
 */
export async function bulkMarkAsRead(request: BulkOperationRequest): Promise<ApiResponse<null>> {
  const response = await apiClient.post<ApiResponse<null>>('/notifications/bulk/read', request)
  return response.data
}

/**
 * 批量删除
 */
export async function bulkDeleteNotifications(request: BulkOperationRequest): Promise<ApiResponse<null>> {
  const response = await apiClient.post<ApiResponse<null>>('/notifications/bulk/delete', request)
  return response.data
}

/**
 * 广播系统通知（需要管理员权限）
 */
export async function broadcastNotification(request: BroadcastNotificationRequest): Promise<ApiResponse<any>> {
  const response = await apiClient.post<ApiResponse<any>>('/notifications/broadcast', request)
  return response.data
}

/**
 * 获取通知设置
 */
export async function getNotificationSettings(): Promise<NotificationSettingsResponse> {
  const response = await apiClient.get<ApiResponse<NotificationSettingsResponse>>('/notifications/settings')
  if (!response.data.data) {
    throw new Error(`获取通知设置失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 更新通知设置
 */
export async function updateNotificationSettings(request: NotificationSettingsRequest): Promise<ApiResponse<null>> {
  const response = await apiClient.put<ApiResponse<null>>('/notifications/settings', request)
  return response.data
}

/**
 * 获取通知统计
 */
export async function getNotificationStats(): Promise<NotificationStatsResponse> {
  const response = await apiClient.get<ApiResponse<NotificationStatsResponse>>('/notifications/stats')
  if (!response.data.data) {
    throw new Error(`获取通知统计失败：服务器响应数据为空`)
  }
  return response.data.data
}

/**
 * 通知相关的便捷操作函数
 */
export const notificationApi = {
  // 基础操作
  getNotifications,
  getNotification,
  markAsRead: markNotificationAsRead,
  markAllAsRead: markAllNotificationsAsRead,
  delete: deleteNotification,

  // 批量操作
  bulkMarkAsRead,
  bulkDelete: bulkDeleteNotifications,

  // 统计和设置
  getUnreadCount,
  getStats: getNotificationStats,
  getSettings: getNotificationSettings,
  updateSettings: updateNotificationSettings,

  // 管理员功能
  broadcast: broadcastNotification
}
