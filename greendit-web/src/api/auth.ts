/**
 * 认证相关API
 * 包含登录、注册、刷新token、获取用户信息等接口
 */

import apiClient from './client'
import type {
  LoginRequest,
  RegisterRequest,
  RefreshTokenRequest,
  AuthResponse,
  RefreshTokenResponse,
  UserDTO,
  ApiResponse,
} from '@/types/api'

/**
 * 用户登录
 * @param credentials 登录凭据(用户名和密码)
 * @returns 认证响应(包含token和用户信息)
 */
export async function login(credentials: LoginRequest): Promise<AuthResponse> {
  const response = await apiClient.post<ApiResponse<AuthResponse>>('/auth/login', credentials)
  if (!response.data.data) {
    throw new Error(`登录失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 用户注册
 * @param credentials 注册信息(用户名、邮箱和密码)
 * @returns 认证响应(包含token和用户信息)
 */
export async function register(credentials: RegisterRequest): Promise<AuthResponse> {
  const response = await apiClient.post<ApiResponse<AuthResponse>>('/auth/register', credentials)
  if (!response.data.data) {
    throw new Error(`注册失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}

/**
 * 刷新访问令牌
 * @param refreshToken 刷新令牌
 * @returns 新的访问令牌
 */
export async function refreshToken(refreshToken: string): Promise<string> {
  const response = await apiClient.post<ApiResponse<RefreshTokenResponse>>('/auth/refresh', {
    refresh_token: refreshToken,
  } as RefreshTokenRequest)
  if (!response.data.data) {
    throw new Error(`刷新令牌失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data.access_token
}

/**
 * 获取当前用户信息
 * @returns 用户信息
 */
export async function getProfile(): Promise<UserDTO> {
  const response = await apiClient.get<ApiResponse<UserDTO>>('/auth/profile')
  if (!response.data.data) {
    throw new Error(`获取用户信息失败：服务器响应数据为空 (状态码: ${response.status})`)
  }
  return response.data.data
}
