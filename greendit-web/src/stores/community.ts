/**
 * 社区 Store
 * 管理社区列表、详情、订阅等功能，集成真实后端API
 */

import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Community } from '@/types/entities'
import type { CommunityDTO, CreateCommunityRequest, CommunityListParams, Pagination } from '@/types/api'
import * as communityApi from '@/api/community'
import { storeLogger } from '@/utils/logger'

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
    is_subscribed: dto.is_subscribed, // 订阅状态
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

export const useCommunityStore = defineStore('community', () => {
  const communities = ref<Community[]>([])
  const subscribedCommunities = ref<Community[]>([])
  const currentCommunity = ref<Community | null>(null)
  const isLoading = ref(false)
  const communitiesPagination = ref<Pagination | null>(null)

  /**
   * 获取社区列表
   */
  const fetchCommunities = async (params?: CommunityListParams, options?: { append?: boolean }) => {
    try {
      isLoading.value = true
      const response = await communityApi.getCommunities(params)
      const newCommunities = (response.data || []).map(convertCommunityDTOToEntity)
      if (options?.append) {
        communities.value.push(...newCommunities)
      } else {
        communities.value = newCommunities
      }
      communitiesPagination.value = response.pagination || null

      storeLogger.info('Fetched communities', {
        metadata: {
          count: communities.value.length,
          page: params?.page
        }
      })
    } catch (error) {
      storeLogger.error('Fetch communities error', undefined, error)
      throw error
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取单个社区详情
   */
  const fetchCommunity = async (communityName: string) => {
    try {
      isLoading.value = true
      const communityDTO = await communityApi.getCommunity(communityName)
      currentCommunity.value = convertCommunityDTOToEntity(communityDTO)

      storeLogger.info('Fetched community', {
        targetId: communityName,
        metadata: { name: communityName }
      })
    } catch (error) {
      storeLogger.error('Fetch community error', undefined, error)
      currentCommunity.value = null
      throw error
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取已订阅的社区列表
   * 获取所有已订阅的社区，支持分页以获取完整列表
   */
  const fetchSubscribedCommunities = async () => {
    try {
      subscribedCommunities.value = []
      let page = 1
      const pageSize = 100
      let hasMore = true
      const maxPages = 50 // 防止无限循环

      // 循环获取所有已订阅的社区
      while (hasMore && page <= maxPages) {
        const response = await communityApi.getCommunities({ page, page_size: pageSize })
        const pageCommunities = response.data || []
        const communities = pageCommunities
          .map(convertCommunityDTOToEntity)
          .filter(c => c.is_subscribed)

        if (communities.length > 0) {
          subscribedCommunities.value.push(...communities)
        }

        if (response.pagination) {
          hasMore = response.pagination.has_next
        } else {
          // 无分页信息时，仅在返回满页时继续
          hasMore = pageCommunities.length === pageSize
        }
        page++
      }

      storeLogger.info('Fetched subscribed communities', {
        metadata: {
          count: subscribedCommunities.value.length
        }
      })
    } catch (error) {
      storeLogger.error('Fetch subscribed communities error', undefined, error)
      subscribedCommunities.value = []
    }
  }

  /**
   * 订阅社区
   * @param communityName 社区名称(使用name而不是id)
   */
  const subscribeToCommunity = async (communityName: string) => {
    // 保存原始状态用于回滚
    const originalStates = new Map<string, { is_subscribed?: boolean; subscribers: number }>()

    const optimisticUpdate = (community: Community) => {
      if (community.name === communityName) {
        originalStates.set('community-' + community.id, {
          is_subscribed: community.is_subscribed,
          subscribers: community.subscribers,
        })
        community.is_subscribed = true
        community.subscribers++
      }
    }

    // 乐观更新
    communities.value.forEach(optimisticUpdate)
    if (currentCommunity.value && currentCommunity.value.name === communityName) {
      optimisticUpdate(currentCommunity.value)
      if (!subscribedCommunities.value.find(c => c.name === communityName)) {
        subscribedCommunities.value.push(currentCommunity.value)
      }
    }

    try {
      await communityApi.subscribeCommunity(communityName)

      storeLogger.info('Subscribed to community', {
        targetId: communityName,
        metadata: { name: communityName }
      })
    } catch (error) {
      // 回滚所有乐观更新
      const rollback = (community: Community) => {
        const original = originalStates.get('community-' + community.id)
        if (original) {
          community.is_subscribed = original.is_subscribed
          community.subscribers = original.subscribers
        }
      }
      communities.value.forEach(rollback)
      if (currentCommunity.value) rollback(currentCommunity.value)
      subscribedCommunities.value = subscribedCommunities.value.filter(
        c => c.name !== communityName
      )

      storeLogger.error('Subscribe error', undefined, error)
      throw error
    }
  }

  /**
   * 取消订阅社区
   * @param communityName 社区名称(使用name而不是id)
   */
  const unsubscribeFromCommunity = async (communityName: string) => {
    // 保存原始状态用于回滚
    const originalStates = new Map<string, { is_subscribed?: boolean; subscribers: number }>()
    const removedFromSubscribed = subscribedCommunities.value.find(c => c.name === communityName)

    const optimisticUpdate = (community: Community) => {
      if (community.name === communityName) {
        originalStates.set('community-' + community.id, {
          is_subscribed: community.is_subscribed,
          subscribers: community.subscribers,
        })
        community.is_subscribed = false
        community.subscribers = Math.max(0, community.subscribers - 1)
      }
    }

    // 乐观更新
    communities.value.forEach(optimisticUpdate)
    if (currentCommunity.value && currentCommunity.value.name === communityName) {
      optimisticUpdate(currentCommunity.value)
    }
    subscribedCommunities.value = subscribedCommunities.value.filter(
      c => c.name !== communityName
    )

    try {
      await communityApi.unsubscribeCommunity(communityName)

      storeLogger.info('Unsubscribed from community', {
        targetId: communityName,
        metadata: { name: communityName }
      })
    } catch (error) {
      // 回滚所有乐观更新
      const rollback = (community: Community) => {
        const original = originalStates.get('community-' + community.id)
        if (original) {
          community.is_subscribed = original.is_subscribed
          community.subscribers = original.subscribers
        }
      }
      communities.value.forEach(rollback)
      if (currentCommunity.value) rollback(currentCommunity.value)
      if (removedFromSubscribed) {
        subscribedCommunities.value.push(removedFromSubscribed)
      }

      storeLogger.error('Unsubscribe error', undefined, error)
      throw error
    }
  }

  /**
   * 创建社区
   */
  const createCommunity = async (communityData: {
    name: string
    description: string
    rules?: string
    icon?: string
    banner?: string
  }) => {
    try {
      isLoading.value = true

      const createData: CreateCommunityRequest = {
        name: communityData.name,
        description: communityData.description,
        rules: communityData.rules,
        icon: communityData.icon,
        banner: communityData.banner,
      }

      const communityDTO = await communityApi.createCommunity(createData)
      const newCommunity = convertCommunityDTOToEntity(communityDTO)

      // 设置为已订阅（创建者自动订阅）
      newCommunity.is_subscribed = true

      communities.value.unshift(newCommunity)
      subscribedCommunities.value.unshift(newCommunity)

      storeLogger.info('Created community', {
        targetId: newCommunity.id,
        targetType: 'community',
        metadata: { name: newCommunity.name }
      })

      return newCommunity

    } catch (error) {
      storeLogger.error('Create community error', undefined, error)
      throw error
    } finally {
      isLoading.value = false
    }
  }

  return {
    communities,
    subscribedCommunities,
    currentCommunity,
    isLoading,
    communitiesPagination,
    fetchCommunities,
    fetchCommunity,
    fetchSubscribedCommunities,
    subscribeToCommunity,
    unsubscribeFromCommunity,
    createCommunity,
  }
})
