/**
 * Tag 输入相关业务逻辑
 * 封装标签搜索、创建、热门标签加载等 API 调用
 */

import { ref } from 'vue'
import * as tagApi from '@/api/tag'
import type { Tag } from '@/types/api'

export function useTagInput() {
  const suggestions = ref<Tag[]>([])
  const popularTags = ref<Tag[]>([])
  const isLoading = ref(false)

  const loadPopularTags = async () => {
    try {
      const response = await tagApi.getPopularTags({ limit: 10 })
      if (response.code === 200 && response.data) {
        popularTags.value = response.data
      }
    } catch (error) {
      console.error('加载热门标签失败:', error)
    }
  }

  const searchTags = async (query: string, selectedTags: Tag[]) => {
    if (!query.trim()) {
      suggestions.value = []
      return
    }

    try {
      isLoading.value = true
      const response = await tagApi.searchTags({ q: query, limit: 8 })

      if (response.code === 200 && response.data) {
        suggestions.value = response.data.filter(
          (tag: Tag) => !selectedTags.some(selected => selected.name === tag.name)
        )
      }
    } catch (error) {
      console.error('搜索标签失败:', error)
      suggestions.value = []
    } finally {
      isLoading.value = false
    }
  }

  const createTag = async (tagName: string): Promise<Tag | null> => {
    try {
      isLoading.value = true
      const response = await tagApi.createTag({ name: tagName })

      if (response.code === 200 && response.data) {
        return response.data
      }
      return null
    } catch (error) {
      console.error('创建标签失败:', error)
      return null
    } finally {
      isLoading.value = false
    }
  }

  return {
    suggestions,
    popularTags,
    isLoading,
    loadPopularTags,
    searchTags,
    createTag,
  }
}
