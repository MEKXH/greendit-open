/**
 * 用户相关API
 * 包含用户信息、个人资料、隐私设置、关注等接口
 */

import apiClient from './client'
import type {
  UserDTO,
  UpdateProfileRequest,
  UpdatePrivacySettingsRequest,
  ChangePasswordRequest,
  PostSavedResponse,
  FollowResponse,
  FollowStatsResponse,
  ApiResponse,
  PaginatedResponse,
  UserContentParams,
  PostListItemDTO,
  CommentDTO,
} from '@/types/api'

// =================== 用户信息 ===================

/**
 * 根据用户名获取用户信息
 * @param username 用户名
 * @returns 用户信息
 */
export async function getUser(username: string): Promise<UserDTO> {
  const response = await apiClient.get<ApiResponse<UserDTO>>(`/users/${username}`)
  if (!response.data.data) {
    throw new Error(`获取用户信息失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 更新用户个人资料
 * @param data 要更新的资料数据
 * @returns 更新后的用户信息
 */
export async function updateProfile(data: UpdateProfileRequest): Promise<UserDTO> {
  const response = await apiClient.put<ApiResponse<UserDTO>>('/users/profile', data)
  if (!response.data.data) {
    throw new Error(`更新资料失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 更新用户隐私设置
 * @param settings 隐私设置
 * @returns 更新后的用户信息
 */
export async function updatePrivacySettings(
  settings: UpdatePrivacySettingsRequest
): Promise<UserDTO> {
  const response = await apiClient.put<ApiResponse<UserDTO>>('/users/privacy', settings)
  if (!response.data.data) {
    throw new Error(`更新隐私设置失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

// /**
//  * 更新用户通知设置
//  * @deprecated 请使用 @/api/notification.ts 中的 updateNotificationSettings
//  * @param settings 通知设置
//  * @returns 更新后的用户信息
//  */
// export async function updateNotificationSettings(
//   settings: UpdateNotificationSettingsRequest
// ): Promise<UserDTO> {
//   const response = await apiClient.put<ApiResponse<UserDTO>>('/users/notifications', settings)
//   return response.data.data!
// }

/**
 * 修改用户密码
 * TODO: 后端暂未实现此接口
 * @param data 密码修改数据
 * @returns 更新后的用户信息
 */
export async function changePassword(data: ChangePasswordRequest): Promise<UserDTO> {
  // const response = await apiClient.put<ApiResponse<UserDTO>>('/users/password', data)
  // return response.data.data!
  console.warn('changePassword not implemented in backend yet', data)
  throw new Error('功能暂未开放')
}

// =================== 用户内容 ===================

/**
 * 获取用户发布的帖子
 * @param username 用户名
 * @param params 查询参数
 * @returns 帖子列表
 */
export async function getUserPosts(username: string, params?: UserContentParams): Promise<PaginatedResponse<PostListItemDTO[]>> {
  const response = await apiClient.get<PaginatedResponse<PostListItemDTO[]>>(`/users/${username}/posts`, {
    params,
  })
  return response.data
}

/**
 * 获取用户的评论
 * @param username 用户名
 * @param params 查询参数
 * @returns 评论列表
 */
export async function getUserComments(username: string, params?: UserContentParams): Promise<PaginatedResponse<CommentDTO[]>> {
  const response = await apiClient.get<PaginatedResponse<CommentDTO[]>>(`/users/${username}/comments`, {
    params,
  })
  return response.data
}

/**
 * 获取用户收藏的帖子
 * @param username 用户名
 * @param params 查询参数
 * @returns 收藏的帖子列表
 */
export async function getSavedPosts(username: string, params?: UserContentParams): Promise<PaginatedResponse<PostListItemDTO[]>> {
  const response = await apiClient.get<PaginatedResponse<PostListItemDTO[]>>(`/users/${username}/saved`, {
    params,
  })
  return response.data
}

/**
 * 获取用户创建的社区
 * @param username 用户名
 * @returns 社区列表
 */
export async function getUserOwnedCommunities(username: string): Promise<any[]> {
  const response = await apiClient.get<ApiResponse<any[]>>(`/users/${username}/owned-comm`)
  return response.data.data ?? []
}

/**
 * 获取用户订阅的社区
 * @param username 用户名
 * @returns 社区列表
 */
export async function getUserSubscriptions(username: string): Promise<any[]> {
  const allSubscriptions: any[] = []
  let page = 1
  const limit = 100
  let hasMore = true
  const maxPages = 50 // 防止无限循环

  while (hasMore && page <= maxPages) {
    const response = await apiClient.get<PaginatedResponse<any[]>>(`/users/${username}/subscriptions`, {
      params: { page, limit }
    })
    const subscriptions = response.data.data || []
    allSubscriptions.push(...subscriptions)

    if (response.data.pagination) {
      hasMore = response.data.pagination.has_next
    } else {
      hasMore = subscriptions.length === limit
    }

    page++
  }

  return allSubscriptions
}

// =================== 帖子收藏 ===================

/**
 * 收藏帖子
 * @param postId 帖子ID
 * @returns 收藏状态
 */
export async function savePost(postId: number): Promise<PostSavedResponse> {
  const response = await apiClient.post<ApiResponse<PostSavedResponse>>(
    `/users/posts/${postId}/save`
  )

  if (!response.data.data) {
    throw new Error(`保存失败：服务器响应数据为空 (状态码: ${response.status})`)
  }

  return response.data.data
}

/**
 * 取消收藏帖子
 * @param postId 帖子ID
 * @returns 收藏状态
 */
export async function unsavePost(postId: number): Promise<PostSavedResponse> {
  const response = await apiClient.delete<ApiResponse<PostSavedResponse>>(
    `/users/posts/${postId}/unsave`
  )

  if (!response.data.data) {
    throw new Error(`取消保存失败：服务器响应数据为空 (状态码: ${response.status})`)
  }

  return response.data.data
}

/**
 * 检查帖子收藏状态
 * @param postId 帖子ID
 * @returns 收藏状态
 */
export async function checkPostSaved(postId: number): Promise<PostSavedResponse> {
  const response = await apiClient.get<ApiResponse<PostSavedResponse>>(
    `/users/posts/${postId}/saved`
  )

  if (!response.data.data) {
    throw new Error(`检查保存状态失败：服务器响应数据为空 (状态码: ${response.status})`)
  }

  return response.data.data
}

// =================== 用户关注 ===================

/**
 * 关注用户
 * @param username 要关注的用户名
 * @returns 关注状态
 */
export async function followUser(username: string): Promise<FollowResponse> {
  const response = await apiClient.post<ApiResponse<FollowResponse>>(`/users/${username}/follow`)
  if (!response.data.data) {
    throw new Error(`关注失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 取消关注用户
 * @param username 要取消关注的用户名
 * @returns 关注状态
 */
export async function unfollowUser(username: string): Promise<FollowResponse> {
  const response = await apiClient.post<ApiResponse<FollowResponse>>(`/users/${username}/unfollow`)
  return response.data.data ?? { is_following: false, username }
}

/**
 * 检查关注状态
 * @param username 用户名
 * @returns 关注状态
 */
export async function checkFollowStatus(username: string): Promise<FollowResponse> {
  const response = await apiClient.get<ApiResponse<FollowResponse>>(`/users/${username}/follow`)
  if (!response.data.data) {
    throw new Error(`检查关注状态失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 获取粉丝列表
 * @param username 用户名
 * @returns 粉丝列表
 */
export async function getFollowers(username: string): Promise<UserDTO[]> {
  const response = await apiClient.get<ApiResponse<UserDTO[]>>(`/users/${username}/followers`)
  return response.data.data ?? []
}

/**
 * 获取关注列表
 * @param username 用户名
 * @returns 关注列表
 */
export async function getFollowing(username: string): Promise<UserDTO[]> {
  const response = await apiClient.get<ApiResponse<UserDTO[]>>(`/users/${username}/following`)
  return response.data.data ?? []
}

/**
 * 获取关注统计
 * @param username 用户名
 * @returns 关注统计
 */
export async function getFollowStats(username: string): Promise<FollowStatsResponse> {
  const response = await apiClient.get<ApiResponse<FollowStatsResponse>>(
    `/users/${username}/follow-stats`
  )
  if (!response.data.data) {
    throw new Error(`获取关注统计失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}
