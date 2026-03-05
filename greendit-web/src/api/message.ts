/**
 * 私信相关 API
 */

import apiClient from './client'
import type {
  ApiResponse,
  PaginatedResponse,
  PaginationParams,
  SendMessageRequest,
  SendMessageResponse,
  MessageResponse,
  ConversationListItem,
  BulkMessageOperationRequest,
  DirectMessageRequest,
  RevokeMessageRequest,
  BatchRevokeMessageRequest
} from '@/types/api'

/**
 * 发送私信（HTTP方式，用于离线消息）
 */
export async function sendMessage(data: SendMessageRequest): Promise<ApiResponse<SendMessageResponse>> {
  const response = await apiClient.post<ApiResponse<SendMessageResponse>>('/messages', data)
  return response.data
}

/**
 * 获取私信详情
 */
export async function getMessage(id: number): Promise<MessageResponse> {
  const response = await apiClient.get<ApiResponse<MessageResponse>>(`/messages/${id}`)
  if (!response.data.data) {
    throw new Error('获取私信详情失败：服务器响应数据为空')
  }
  return response.data.data
}

/**
 * 获取与特定用户的对话历史
 */
export async function getConversation(
  userId: number,
  params?: PaginationParams
): Promise<PaginatedResponse<MessageResponse[]>> {
  const response = await apiClient.get<PaginatedResponse<MessageResponse[]>>(`/messages/conversation/${userId}`, { params })
  return response.data
}

/**
 * 标记私信为已读
 */
export async function markAsRead(id: number): Promise<ApiResponse<void>> {
  const response = await apiClient.put<ApiResponse<void>>(`/messages/${id}/read`)
  return response.data
}

/**
 * 删除私信
 */
export async function deleteMessage(id: number): Promise<ApiResponse<void>> {
  const response = await apiClient.delete<ApiResponse<void>>(`/messages/${id}`)
  return response.data
}

/**
 * 获取未读消息数量
 */
export async function getUnreadCount(): Promise<{ unread_count: number }> {
  const response = await apiClient.get<ApiResponse<{ unread_count: number }>>('/messages/unread/count')
  if (!response.data.data) {
    throw new Error('获取未读消息数量失败：服务器响应数据为空')
  }
  return response.data.data
}

/**
 * 批量标记为已读
 */
export async function bulkMarkAsRead(data: BulkMessageOperationRequest): Promise<ApiResponse<void>> {
  const response = await apiClient.post<ApiResponse<void>>('/messages/bulk/read', data)
  return response.data
}

/**
 * 批量删除
 */
export async function bulkDelete(data: BulkMessageOperationRequest): Promise<ApiResponse<void>> {
  const response = await apiClient.post<ApiResponse<void>>('/messages/bulk/delete', data)
  return response.data
}

/**
 * 搜索私信
 */
export async function searchMessages(
  keyword: string,
  params?: PaginationParams & { start_date?: string; end_date?: string }
): Promise<PaginatedResponse<MessageResponse[]>> {
  const response = await apiClient.get<PaginatedResponse<MessageResponse[]>>('/messages/search', {
    params: { keyword, ...params }
  })
  return response.data
}

/**
 * 获取会话列表（包含简化用户信息和未读数）
 */
export async function getConversations(params?: PaginationParams): Promise<PaginatedResponse<ConversationListItem[]>> {
  const response = await apiClient.get<PaginatedResponse<ConversationListItem[]>>('/messages/conversations', { params })
  return response.data
}

/**
 * 标记会话为已读
 */
export async function markConversationAsRead(userId: number): Promise<ApiResponse<void>> {
  const response = await apiClient.put<ApiResponse<void>>(`/messages/conversation/${userId}/read`)
  return response.data
}

/**
 * 删除会话
 */
export async function deleteConversation(userId: number): Promise<ApiResponse<void>> {
  const response = await apiClient.delete<ApiResponse<void>>(`/messages/conversation/${userId}`)
  return response.data
}

// =============================================================================
// WebSocket 实时通信功能
// =============================================================================

/**
 * 发送实时私信（通过HTTP接口，自动推送WebSocket消息）
 */
export async function sendRealtimeMessage(data: DirectMessageRequest): Promise<ApiResponse<{
  sent: boolean
  recipient_online: boolean
  timestamp: number
  message_id: number
  conversation_id?: number
  message: string
}>> {
  const response = await apiClient.post<ApiResponse<{
    sent: boolean
    recipient_online: boolean
    timestamp: number
    message_id: number
    conversation_id?: number
    message: string
  }>>('/messages/send', data)
  return response.data
}

/**
 * 获取在线用户列表
 */
export async function getOnlineUsers(): Promise<{
  online_users: number[]
  online_count: number
  timestamp: number
}> {
  const response = await apiClient.get<ApiResponse<{
    online_users: number[]
    online_count: number
    timestamp: number
  }>>('/messages/online')
  if (!response.data.data) {
    throw new Error('获取在线用户列表失败：服务器响应数据为空')
  }
  return response.data.data
}

/**
 * 检查用户在线状态
 */
export async function checkUserOnlineStatus(userId: number): Promise<{
  user_id: number
  is_online: boolean
  timestamp: number
}> {
  const response = await apiClient.get<ApiResponse<{
    user_id: number
    is_online: boolean
    timestamp: number
  }>>(`/messages/status/${userId}`)
  if (!response.data.data) {
    throw new Error('检查用户在线状态失败：服务器响应数据为空')
  }
  return response.data.data
}

// =============================================================================
// 消息撤回功能
// =============================================================================

/**
 * 撤回单条消息（2分钟内有效）
 */
export async function revokeMessage(
  messageId: number,
  data?: RevokeMessageRequest
): Promise<ApiResponse<void>> {
  const response = await apiClient.post<ApiResponse<void>>(`/messages/${messageId}/revoke`, data || {})
  return response.data
}

/**
 * 批量撤回消息（2分钟内有效）
 */
export async function batchRevokeMessages(data: BatchRevokeMessageRequest): Promise<ApiResponse<void>> {
  const response = await apiClient.post<ApiResponse<void>>('/messages/batch/revoke', data)
  return response.data
}

/**
 * 获取已撤回的消息列表
 */
export async function getRevokedMessages(params?: PaginationParams): Promise<PaginatedResponse<MessageResponse[]>> {
  const response = await apiClient.get<PaginatedResponse<MessageResponse[]>>('/messages/revoked', { params })
  return response.data
}
