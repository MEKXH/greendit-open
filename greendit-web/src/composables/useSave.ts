/**
 * 收藏组合式函数
 * 提供帖子收藏功能
 */

import { ref } from 'vue'
import { savePost, unsavePost, checkPostSaved, getSavedPosts } from '@/api/user'
import type { SavePostResponse, UnsavePostResponse } from '@/types/api'
import { apiLogger } from '@/utils/logger'

/**
 * 帖子收藏组合式函数
 */
export function usePostSave() {
  const isSaving = ref(false)
  const error = ref<string | null>(null)

  /**
   * 收藏帖子
   */
  const save = async (postId: number): Promise<SavePostResponse | null> => {
    try {
      isSaving.value = true
      error.value = null

      const result = await savePost(postId)

      apiLogger.info('Post saved successfully', { targetId: postId, action: 'save_post' }, result)
      return result
    } catch (err: any) {
      const errorMessage = err.response?.data?.message || err.message || '收藏失败'
      error.value = errorMessage
      apiLogger.error('Save post error', { targetId: postId, action: 'save_post_error' }, err)
      throw err
    } finally {
      isSaving.value = false
    }
  }

  /**
   * 取消收藏帖子
   */
  const unsave = async (postId: number): Promise<UnsavePostResponse | null> => {
    try {
      isSaving.value = true
      error.value = null

      const result = await unsavePost(postId)

      apiLogger.info('Post unsaved successfully', { targetId: postId, action: 'unsave_post' }, result)
      return result
    } catch (err: any) {
      const errorMessage = err.response?.data?.message || err.message || '取消收藏失败'
      error.value = errorMessage
      apiLogger.error('Unsave post error', { targetId: postId, action: 'unsave_post_error' }, err)
      throw err
    } finally {
      isSaving.value = false
    }
  }

  /**
   * 切换收藏状态
   * @param postId 帖子ID
   * @param currentlySaved 当前是否已收藏
   */
  const toggleSave = async (postId: number, currentlySaved: boolean): Promise<SavePostResponse | UnsavePostResponse | null> => {
    if (currentlySaved) {
      return await unsave(postId)
    } else {
      return await save(postId)
    }
  }

  /**
   * 检查帖子收藏状态
   */
  const checkSaved = async (postId: number): Promise<boolean> => {
    try {
      const result = await checkPostSaved(postId)
      return result.is_saved
    } catch (err: any) {
      apiLogger.error('Check post saved error', { targetId: postId, action: 'check_saved_error' }, err)
      return false
    }
  }

  return {
    isSaving,
    error,
    save,
    unsave,
    toggleSave,
    checkSaved,
  }
}

/**
 * 用户收藏列表组合式函数
 */
export function useSavedPosts(username: string) {
  const savedPosts = ref<any[]>([])
  const isLoading = ref(false)
  const error = ref<string | null>(null)
  const pagination = ref({
    page: 1,
    page_size: 10,
    total: 0,
    total_pages: 0,
    has_next: false,
    has_prev: false,
  })

  /**
   * 获取收藏列表
   */
  const fetchSavedPosts = async (page = 1, limit = 10) => {
    try {
      isLoading.value = true
      error.value = null

      const response = await getSavedPosts(username, { page, page_size: limit })
      savedPosts.value = response.data || []

      if (response.pagination) {
        pagination.value = response.pagination
      }

      apiLogger.info('Fetched saved posts', { userId: username, action: 'fetch_saved_posts' }, { page, count: savedPosts.value.length })
    } catch (err: any) {
      error.value = err.response?.data?.message || err.message || '获取收藏列表失败'
      apiLogger.error('Fetch saved posts error', { userId: username, action: 'fetch_saved_posts_error' }, { page }, err)
      savedPosts.value = []
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 加载更多
   */
  const loadMore = async () => {
    if (!pagination.value.has_next) return
    await fetchSavedPosts(pagination.value.page + 1, pagination.value.page_size)
  }

  return {
    savedPosts,
    isLoading,
    error,
    pagination,
    fetchSavedPosts,
    loadMore,
  }
}
