/**
 * 社区相关的组合式函数
 * 处理社区的获取、创建、更新、删除、订阅等功能
 */

import { ref } from 'vue'
import * as communityApi from '@/api/community'
import type { Community } from '@/types/entities'
import type {
  CommunityDTO,
  CreateCommunityRequest,
  UpdateCommunityRequest,
  CommunityListParams,
  SubscribeCommunityRequest,
  UpdateSubscriptionSettingsRequest,
} from '@/types/api'

/**
 * 将社区DTO转换为前端Community实体
 */
function convertCommunityDTOToEntity(dto: CommunityDTO): Community {
  return {
    id: dto.id,
    name: dto.name,
    title: dto.title,
    display_name: dto.title, // 兼容旧字段
    description: dto.description,
    icon: dto.icon,
    banner: dto.banner,
    category: dto.category,
    language: dto.language,
    rules: dto.rules,
    guidelines: dto.guidelines,
    subscribers: dto.subscribers,
    member_count: dto.subscribers, // 兼容旧字段
    post_count: dto.post_count,
    is_private: dto.is_private,
    is_archived: dto.is_archived,
    require_approval: dto.require_approval,
    owner_id: dto.owner_id,
    creator: dto.user ? {
      id: dto.user.id,
      username: dto.user.username,
      avatar: dto.user.avatar,
      karma: dto.user.karma,
    } : undefined,
    created_at: dto.created_at,
    updated_at: dto.updated_at,
  }
}

/**
 * 社区列表相关功能
 */
export function useCommunityList() {
  const communities = ref<Community[]>([])
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const pagination = ref({
    page: 1,
    page_size: 20,
    total: 0,
    total_pages: 0,
    has_next: false,
    has_prev: false,
  })

  /**
   * 获取社区列表
   */
  const fetchCommunities = async (params?: CommunityListParams) => {
    isLoading.value = true
    error.value = null
    try {
      const response = await communityApi.getCommunities(params)
      communities.value = (response.data || []).map(convertCommunityDTOToEntity)
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch communities'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 加载更多社区
   */
  const loadMore = async (params?: CommunityListParams) => {
    if (!pagination.value.has_next || isLoading.value) return

    const nextPage = pagination.value.page + 1
    isLoading.value = true
    error.value = null
    try {
      const response = await communityApi.getCommunities({ ...params, page: nextPage })
      const newCommunities = (response.data || []).map(convertCommunityDTOToEntity)
      communities.value.push(...newCommunities)
      if (response.pagination) {
        pagination.value = response.pagination
      }
    } catch (err: any) {
      error.value = err.message || 'Failed to load more communities'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 搜索社区
   */
  const searchCommunities = async (keyword: string, params?: Omit<CommunityListParams, 'search'>) => {
    await fetchCommunities({ ...params, search: keyword })
  }

  return {
    communities,
    isLoading,
    error,
    pagination,
    fetchCommunities,
    loadMore,
    searchCommunities,
  }
}

/**
 * 单个社区相关功能
 */
export function useCommunity() {
  const community = ref<Community | null>(null)
  const isLoading = ref(false)
  const isSubmitting = ref(false)
  const error = ref<string | null>(null)

  /**
   * 获取社区详情
   */
  const fetchCommunity = async (name: string) => {
    isLoading.value = true
    error.value = null
    try {
      const communityDTO = await communityApi.getCommunity(name)
      community.value = convertCommunityDTOToEntity(communityDTO)
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch community'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 创建社区
   */
  const createCommunity = async (data: CreateCommunityRequest) => {
    isSubmitting.value = true
    error.value = null
    try {
      const communityDTO = await communityApi.createCommunity(data)
      const newCommunity = convertCommunityDTOToEntity(communityDTO)
      community.value = newCommunity
      return newCommunity
    } catch (err: any) {
      error.value = err.message || 'Failed to create community'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  /**
   * 更新社区
   */
  const updateCommunity = async (name: string, data: UpdateCommunityRequest) => {
    isSubmitting.value = true
    error.value = null
    try {
      const communityDTO = await communityApi.updateCommunity(name, data)
      const updatedCommunity = convertCommunityDTOToEntity(communityDTO)
      community.value = updatedCommunity
      return updatedCommunity
    } catch (err: any) {
      error.value = err.message || 'Failed to update community'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  /**
   * 删除社区
   */
  const deleteCommunity = async (name: string) => {
    isSubmitting.value = true
    error.value = null
    try {
      await communityApi.deleteCommunity(name)
      community.value = null
    } catch (err: any) {
      error.value = err.message || 'Failed to delete community'
      throw err
    } finally {
      isSubmitting.value = false
    }
  }

  return {
    community,
    isLoading,
    isSubmitting,
    error,
    fetchCommunity,
    createCommunity,
    updateCommunity,
    deleteCommunity,
  }
}

/**
 * 社区订阅相关功能
 */
export function useCommunitySubscription() {
  const isSubscribed = ref(false)
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  /**
   * 检查订阅状态
   */
  const checkSubscription = async (name: string) => {
    isLoading.value = true
    error.value = null
    try {
      const response = await communityApi.checkSubscription(name)
      isSubscribed.value = response.is_subscribed
      return response.is_subscribed
    } catch (err: any) {
      error.value = err.message || 'Failed to check subscription'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 订阅社区
   */
  const subscribe = async (name: string, options?: SubscribeCommunityRequest) => {
    isLoading.value = true
    error.value = null
    try {
      await communityApi.subscribeCommunity(name, options)
      isSubscribed.value = true
    } catch (err: any) {
      error.value = err.message || 'Failed to subscribe'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 取消订阅社区
   */
  const unsubscribe = async (name: string) => {
    isLoading.value = true
    error.value = null
    try {
      await communityApi.unsubscribeCommunity(name)
      isSubscribed.value = false
    } catch (err: any) {
      error.value = err.message || 'Failed to unsubscribe'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 切换订阅状态
   */
  const toggleSubscription = async (name: string, options?: SubscribeCommunityRequest) => {
    if (isSubscribed.value) {
      await unsubscribe(name)
    } else {
      await subscribe(name, options)
    }
  }

  /**
   * 更新订阅设置
   */
  const updateSettings = async (name: string, settings: UpdateSubscriptionSettingsRequest) => {
    isLoading.value = true
    error.value = null
    try {
      await communityApi.updateSubscriptionSettings(name, settings)
    } catch (err: any) {
      error.value = err.message || 'Failed to update subscription settings'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取订阅统计
   */
  const getStats = async (name: string) => {
    isLoading.value = true
    error.value = null
    try {
      const stats = await communityApi.getSubscriptionStats(name)
      return stats
    } catch (err: any) {
      error.value = err.message || 'Failed to fetch subscription stats'
      throw err
    } finally {
      isLoading.value = false
    }
  }

  return {
    isSubscribed,
    isLoading,
    error,
    checkSubscription,
    subscribe,
    unsubscribe,
    toggleSubscription,
    updateSettings,
    getStats,
  }
}
