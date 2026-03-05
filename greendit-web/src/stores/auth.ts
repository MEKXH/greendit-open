import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User } from '@/types/entities'
import { authLogger, logUserAction, createErrorContext } from '@/utils/logger'
import * as authApi from '@/api/auth'
import type { LoginRequest, RegisterRequest } from '@/types/api'
import { convertPrivacySettingsDTO, isAuthError } from '@/utils/typeConverters'
import { showError } from '@/composables/useToast'

// Token过期检查间隔(毫秒)
const TOKEN_CHECK_INTERVAL = 5 * 60 * 1000 // 5分钟

// 使用API类型定义
export type LoginCredentials = LoginRequest
export type RegisterCredentials = RegisterRequest

/**
 * 认证状态管理Store
 * 使用Pinia创建全局状态管理,处理用户的登录、注册、登出等操作
 */
export const useAuthStore = defineStore('auth', () => {
  // =================== 状态定义 ===================

  /**
   * 当前登录用户的信息
   */
  const user = ref<User | null>(null)

  /**
   * 访问令牌,用于API请求的身份验证
   */
  const accessToken = ref<string | null>(null)

  /**
   * 刷新令牌,用于获取新的访问令牌
   */
  const refreshToken = ref<string | null>(null)

  /**
   * Token检查定时器
   */
  let tokenCheckTimer: number | null = null

  /**
   * 加载状态标识,用于显示loading动画
   */
  const isLoading = ref(false)

  // =================== 计算属性 ===================

  /**
   * 用户是否已认证的计算属性
   */
  const isAuthenticated = computed(() => !!accessToken.value && !!user.value)

  /**
   * 用户是否为管理员
   */
  const isAdmin = computed(() => {
    return !!user.value && (user.value as any).role === 'admin'
  })

  // =================== 操作方法 ===================

  /**
   * 用户登录方法
   */
  const login = async (credentials: LoginCredentials) => {
    try {
      isLoading.value = true

      // 调用后端登录API
      const data = await authApi.login(credentials)

      // 保存token和用户信息
      accessToken.value = data.access_token
      refreshToken.value = data.refresh_token
      user.value = {
        id: data.user.id,
        username: data.user.username,
        email: data.user.email,
        avatar: data.user.avatar,
        bio: data.user.bio,
        karma: data.user.karma,
        online_status: data.user.online_status,
        created_at: data.user.created_at,
        // 个人信息字段
        age: data.user.age,
        gender: data.user.gender,
        address: data.user.address,
        birthday: data.user.birthday,
        website: data.user.website,
        occupation: data.user.occupation,
        interests: data.user.interests,
        // 隐私设置
        privacy_settings: convertPrivacySettingsDTO(data.user.privacy_settings),
      }

      // 持久化存储
      localStorage.setItem('auth_access_token', data.access_token)
      localStorage.setItem('auth_refresh_token', data.refresh_token)
      localStorage.setItem('auth_user', JSON.stringify(user.value))

      // 启动token检查定时器
      startTokenCheckTimer()

      // 使用新的用户行为日志
      logUserAction('login', String(data.user.id), 'user', data.user.id, {
        username: credentials.username,
        loginMethod: 'email_password'
      })
    } catch (error) {
      // 使用新的错误上下文
      const errorContext = createErrorContext({
        errorType: error?.constructor?.name || 'UnknownError',
        componentName: 'AuthStore',
        functionName: 'login',
        metadata: { username: credentials.username }
      })

      authLogger.error('Login failed', errorContext, error)

      // 显示错误提示
      showError('登录失败，请检查用户名和密码', {
        duration: 4000,
        dismissible: true,
      })

      throw error
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 用户注册方法
   */
  const register = async (credentials: RegisterCredentials) => {
    try {
      isLoading.value = true

      // 调用后端注册API
      const data = await authApi.register(credentials)

      // 注册成功后自动登录
      accessToken.value = data.access_token
      refreshToken.value = data.refresh_token
      user.value = {
        id: data.user.id,
        username: data.user.username,
        email: data.user.email,
        avatar: data.user.avatar,
        bio: data.user.bio,
        karma: data.user.karma,
        online_status: data.user.online_status,
        created_at: data.user.created_at,
        // 个人信息字段
        age: data.user.age,
        gender: data.user.gender,
        address: data.user.address,
        birthday: data.user.birthday,
        website: data.user.website,
        occupation: data.user.occupation,
        interests: data.user.interests,
        // 隐私设置
        privacy_settings: convertPrivacySettingsDTO(data.user.privacy_settings),
      }

      // 持久化存储
      localStorage.setItem('auth_access_token', data.access_token)
      localStorage.setItem('auth_refresh_token', data.refresh_token)
      localStorage.setItem('auth_user', JSON.stringify(user.value))

      // 启动token检查定时器
      startTokenCheckTimer()

      authLogger.info('Registration successful', {
        userId: String(data.user.id),
        action: 'register',
        metadata: { username: credentials.username, email: credentials.email }
      })
    } catch (error) {
      authLogger.error('Register error', {
        action: 'register_failed',
        metadata: { username: credentials.username, email: credentials.email }
      }, error)

      // 显示错误提示
      showError('注册失败，请检查信息是否正确', {
        duration: 4000,
        dismissible: true,
      })

      throw error
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 用户登出方法
   */
  const logout = () => {
    stopTokenCheckTimer()

    // 在清除用户信息前获取用户ID和用户名用于日志
    const userId = user.value?.id
    const username = user.value?.username

    user.value = null
    accessToken.value = null
    refreshToken.value = null

    localStorage.removeItem('auth_access_token')
    localStorage.removeItem('auth_refresh_token')
    localStorage.removeItem('auth_user')

    if (userId) {
      logUserAction('logout', String(userId), 'user', userId, {
        username: username
      })
    }
  }

  /**
   * 初始化认证状态
   * 从localStorage恢复登录状态并从服务器获取最新用户信息
   */
  const initializeAuth = async () => {
    const storedAccessToken = localStorage.getItem('auth_access_token')
    const storedRefreshToken = localStorage.getItem('auth_refresh_token')
    const storedUser = localStorage.getItem('auth_user')

    if (storedAccessToken && storedRefreshToken && storedUser) {
      try {
        accessToken.value = storedAccessToken
        refreshToken.value = storedRefreshToken
        user.value = JSON.parse(storedUser)

        // 启动token检查定时器
        startTokenCheckTimer()

        // 从服务器获取最新用户信息
        try {
          const currentUser = await authApi.getProfile()
          user.value = {
            id: currentUser.id,
            username: currentUser.username,
            email: currentUser.email,
            avatar: currentUser.avatar,
            bio: currentUser.bio,
            karma: currentUser.karma,
            online_status: currentUser.online_status,
            created_at: currentUser.created_at,
            // 个人信息字段
            age: currentUser.age,
            gender: currentUser.gender,
            address: currentUser.address,
            birthday: currentUser.birthday,
            website: currentUser.website,
            occupation: currentUser.occupation,
            interests: currentUser.interests,
            // 隐私设置
            privacy_settings: convertPrivacySettingsDTO(currentUser.privacy_settings),
          }
          localStorage.setItem('auth_user', JSON.stringify(user.value))
          authLogger.info('User profile refreshed on init')
        } catch (error) {
          authLogger.warn('Failed to refresh user info on init', undefined, error)
          // 只有在认证错误时才登出
          if (isAuthError(error)) {
            authLogger.info('Token expired, logging out')
            logout()
          }
        }
      } catch (error) {
        authLogger.error('Failed to parse stored user data', undefined, error)
        logout()
      }
    }
  }

  /**
   * 更新用户信息
   */
  const updateUser = (updatedUser: Partial<User>) => {
    if (user.value) {
      user.value = { ...user.value, ...updatedUser }
      localStorage.setItem('auth_user', JSON.stringify(user.value))
    }
  }

  /**
   * 从服务器刷新用户信息
   */
  const refreshUserInfo = async () => {
    if (!accessToken.value) {
      return
    }

    try {
      const currentUser = await authApi.getProfile()
      user.value = {
        id: currentUser.id,
        username: currentUser.username,
        email: currentUser.email,
        avatar: currentUser.avatar,
        bio: currentUser.bio,
        karma: currentUser.karma,
        online_status: currentUser.online_status,
        created_at: currentUser.created_at,
        // 个人信息字段
        age: currentUser.age,
        gender: currentUser.gender,
        address: currentUser.address,
        birthday: currentUser.birthday,
        website: currentUser.website,
        occupation: currentUser.occupation,
        interests: currentUser.interests,
        // 隐私设置
        privacy_settings: convertPrivacySettingsDTO(currentUser.privacy_settings),
      }
      localStorage.setItem('auth_user', JSON.stringify(user.value))
      authLogger.info('User profile refreshed')
    } catch (error) {
      authLogger.warn('Failed to refresh user info', undefined, error)
      if (isAuthError(error)) {
        logout()
      }
    }
  }

  /**
   * 刷新访问令牌
   */
  const refreshAccessToken = async () => {
    if (!refreshToken.value) {
      authLogger.warn('No refresh token available')
      logout()
      return null
    }

    try {
      const newAccessToken = await authApi.refreshToken(refreshToken.value)
      accessToken.value = newAccessToken
      localStorage.setItem('auth_access_token', newAccessToken)
      authLogger.info('Access token refreshed successfully')
      return newAccessToken
    } catch (error) {
      authLogger.error('Failed to refresh access token', undefined, error)
      logout()
      return null
    }
  }

  /**
   * 启动token过期检查定时器
   */
  const startTokenCheckTimer = () => {
    if (tokenCheckTimer) {
      clearInterval(tokenCheckTimer)
    }

    if (isAuthenticated.value) {
      tokenCheckTimer = window.setInterval(() => {
        checkAndRefreshToken()
      }, TOKEN_CHECK_INTERVAL)
    }
  }

  /**
   * 停止token过期检查定时器
   */
  const stopTokenCheckTimer = () => {
    if (tokenCheckTimer) {
      clearInterval(tokenCheckTimer)
      tokenCheckTimer = null
    }
  }

  /**
   * 检查并自动刷新token
   */
  const checkAndRefreshToken = async () => {
    if (!accessToken.value || !refreshToken.value) {
      return
    }

    try {
      // 尝试获取用户信息来检查token是否有效
      await authApi.getProfile()
    } catch (error) {
      // 如果是401错误,尝试刷新token
      if (isAuthError(error)) {
        authLogger.info('Access token expired, attempting to refresh')
        await refreshAccessToken()
      }
    }
  }

  /**
   * 清理所有资源（HMR / store 销毁时调用）
   */
  const $dispose = () => {
    stopTokenCheckTimer()
  }

  // =================== 返回公共接口 ===================

  return {
    // 状态
    user,
    accessToken,
    refreshToken,
    isLoading,
    isAuthenticated,
    isAdmin,

    // 方法
    login,
    register,
    logout,
    initializeAuth,
    updateUser,
    refreshUserInfo,
    refreshAccessToken,
    startTokenCheckTimer,
    stopTokenCheckTimer,
    checkAndRefreshToken,
    $dispose,
  }
})
