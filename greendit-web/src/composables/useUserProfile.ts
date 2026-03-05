/**
 * 用户个人资料相关的组合式函数
 * 处理用户资料的获取、更新、关注等功能
 */

import { ref } from 'vue'
import type { User } from '@/types/entities'
import * as userApi from '@/api/user'
import type { UpdateProfileRequest, UpdatePrivacySettingsRequest } from '@/types/api'

export function useUserProfile() {
  const user = ref<User | null>(null)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  /**
   * 获取用户信息
   */
  const fetchUser = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      const userData = await userApi.getUser(username)
      user.value = {
        id: userData.id,
        username: userData.username,
        email: userData.email,
        avatar: userData.avatar,
        bio: userData.bio,
        karma: userData.karma,
        online_status: userData.online_status,
        created_at: userData.created_at,
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch user'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 更新用户资料
   */
  const updateProfile = async (data: UpdateProfileRequest) => {
    isLoading.value = true
    error.value = null
    try {
      const updatedUser = await userApi.updateProfile(data)
      user.value = {
        id: updatedUser.id,
        username: updatedUser.username,
        email: updatedUser.email,
        avatar: updatedUser.avatar,
        bio: updatedUser.bio,
        karma: updatedUser.karma,
        online_status: updatedUser.online_status,
        created_at: updatedUser.created_at,
      }
      return updatedUser
    } catch (err: any) {
      error.value = err.message || 'Failed to update profile'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 更新隐私设置
   */
  const updatePrivacySettings = async (settings: UpdatePrivacySettingsRequest) => {
    isLoading.value = true
    error.value = null
    try {
      const updatedUser = await userApi.updatePrivacySettings(settings)
      user.value = {
        id: updatedUser.id,
        username: updatedUser.username,
        email: updatedUser.email,
        avatar: updatedUser.avatar,
        bio: updatedUser.bio,
        karma: updatedUser.karma,
        online_status: updatedUser.online_status,
        created_at: updatedUser.created_at,
      }
      return updatedUser
    } catch (err: any) {
      error.value = err.message || 'Failed to update privacy settings'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  return {
    user,
    isLoading,
    error,
    fetchUser,
    updateProfile,
    updatePrivacySettings,
  }
}

/**
 * 用户关注相关的组合式函数
 */
export function useUserFollow() {
  const isFollowing = ref(false)
  const followers = ref<User[]>([])
  const following = ref<User[]>([])
  const followerCount = ref(0)
  const followingCount = ref(0)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  /**
   * 关注用户
   */
  const followUser = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      const result = await userApi.followUser(username)
      isFollowing.value = result.is_following
    } catch (err: any) {
      error.value = err.message || 'Failed to follow user'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 取消关注用户
   */
  const unfollowUser = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      const result = await userApi.unfollowUser(username)
      isFollowing.value = result.is_following
    } catch (err: any) {
      error.value = err.message || 'Failed to unfollow user'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 检查关注状态
   */
  const checkFollowStatus = async (username: string) => {
    try {
      const result = await userApi.checkFollowStatus(username)
      isFollowing.value = result.is_following
    } catch (err: any) {
      error.value = err.message || 'Failed to check follow status'
    }
  }

  /**
   * 获取粉丝列表
   */
  const fetchFollowers = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      const users = await userApi.getFollowers(username)
      followers.value = users.map((u) => ({
        id: u.id,
        username: u.username,
        email: u.email,
        avatar: u.avatar,
        bio: u.bio,
        karma: u.karma,
        online_status: u.online_status,
        created_at: u.created_at,
      }))
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch followers'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取关注列表
   */
  const fetchFollowing = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      const users = await userApi.getFollowing(username)
      following.value = users.map((u) => ({
        id: u.id,
        username: u.username,
        email: u.email,
        avatar: u.avatar,
        bio: u.bio,
        karma: u.karma,
        online_status: u.online_status,
        created_at: u.created_at,
      }))
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch following'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取关注统计
   */
  const fetchFollowStats = async (username: string) => {
    try {
      const stats = await userApi.getFollowStats(username)
      followerCount.value = stats.followers_count
      followingCount.value = stats.following_count
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch follow stats'
    }
  }

  return {
    isFollowing,
    followers,
    following,
    followerCount,
    followingCount,
    isLoading,
    error,
    followUser,
    unfollowUser,
    checkFollowStatus,
    fetchFollowers,
    fetchFollowing,
    fetchFollowStats,
  }
}

/**
 * 用户内容相关的组合式函数
 */
export function useUserContent() {
  const posts = ref<any[]>([])
  const comments = ref<any[]>([])
  const savedPosts = ref<any[]>([])
  const ownedCommunities = ref<any[]>([])
  const subscriptions = ref<any[]>([])
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  /**
   * 获取用户发布的帖子
   */
  const fetchUserPosts = async (username: string, params?: any) => {
    isLoading.value = true
    error.value = null
    try {
      const response = await userApi.getUserPosts(username, params)
      posts.value = response.data
      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch user posts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取用户的评论
   */
  const fetchUserComments = async (username: string, params?: any) => {
    isLoading.value = true
    error.value = null
    try {
      const response = await userApi.getUserComments(username, params)
      comments.value = response.data
      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch user comments'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取用户收藏的帖子
   */
  const fetchSavedPosts = async (username: string, params?: any) => {
    isLoading.value = true
    error.value = null
    try {
      const response = await userApi.getSavedPosts(username, params)
      savedPosts.value = response.data
      return response
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch saved posts'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取用户创建的社区
   */
  const fetchOwnedCommunities = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      ownedCommunities.value = await userApi.getUserOwnedCommunities(username)
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch owned communities'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取用户订阅的社区
   */
  const fetchSubscriptions = async (username: string) => {
    isLoading.value = true
    error.value = null
    try {
      subscriptions.value = await userApi.getUserSubscriptions(username)
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch subscriptions'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  return {
    posts,
    comments,
    savedPosts,
    ownedCommunities,
    subscriptions,
    isLoading,
    error,
    fetchUserPosts,
    fetchUserComments,
    fetchSavedPosts,
    fetchOwnedCommunities,
    fetchSubscriptions,
  }
}

/**
 * 帖子收藏相关的组合式函数
 */
export function usePostSave() {
  const isSaved = ref(false)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  /**
   * 收藏帖子
   */
  const savePost = async (postId: number) => {
    isLoading.value = true
    error.value = null
    try {
      const result = await userApi.savePost(postId)
      isSaved.value = result.is_saved
    } catch (err: any) {
      error.value = err.message || 'Failed to save post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 取消收藏帖子
   */
  const unsavePost = async (postId: number) => {
    isLoading.value = true
    error.value = null
    try {
      const result = await userApi.unsavePost(postId)
      isSaved.value = result.is_saved
    } catch (err: any) {
      error.value = err.message || 'Failed to unsave post'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 检查帖子收藏状态
   */
  const checkPostSaved = async (postId: number) => {
    try {
      const result = await userApi.checkPostSaved(postId)
      isSaved.value = result.is_saved
    } catch (err: any) {
      error.value = err.message || 'Failed to check post save status'
    }
  }

  return {
    isSaved,
    isLoading,
    error,
    savePost,
    unsavePost,
    checkPostSaved,
  }
}
