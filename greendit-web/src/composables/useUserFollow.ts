import { ref } from 'vue'
import * as userApi from '@/api/user'
import type { UserDTO, FollowStatsResponse } from '@/types/api'

export function useFollowStats() {
  const stats = ref<FollowStatsResponse>({ followers_count: 0, following_count: 0 })
  const isLoading = ref(false)

  const fetchStats = async (username: string) => {
    try {
      isLoading.value = true
      stats.value = await userApi.getFollowStats(username)
    } catch {
      stats.value = { followers_count: 0, following_count: 0 }
    } finally {
      isLoading.value = false
    }
  }

  return { stats, isLoading, fetchStats }
}

export function useFollowerList() {
  const followers = ref<UserDTO[]>([])
  const isLoading = ref(false)

  const fetchFollowers = async (username: string) => {
    try {
      isLoading.value = true
      followers.value = await userApi.getFollowers(username)
    } catch {
      followers.value = []
    } finally {
      isLoading.value = false
    }
  }

  return { followers, isLoading, fetchFollowers }
}

export function useFollowingList() {
  const following = ref<UserDTO[]>([])
  const isLoading = ref(false)

  const fetchFollowing = async (username: string) => {
    try {
      isLoading.value = true
      following.value = await userApi.getFollowing(username)
    } catch {
      following.value = []
    } finally {
      isLoading.value = false
    }
  }

  return { following, isLoading, fetchFollowing }
}

export function useFollowAction() {
  const isFollowing = ref(false)
  const isLoading = ref(false)

  const checkStatus = async (username: string) => {
    try {
      const result = await userApi.checkFollowStatus(username)
      isFollowing.value = result.is_following
    } catch {
      isFollowing.value = false
    }
  }

  const toggleFollow = async (username: string) => {
    try {
      isLoading.value = true
      if (isFollowing.value) {
        await userApi.unfollowUser(username)
        isFollowing.value = false
      } else {
        await userApi.followUser(username)
        isFollowing.value = true
      }
    } finally {
      isLoading.value = false
    }
  }

  return { isFollowing, isLoading, checkStatus, toggleFollow }
}
