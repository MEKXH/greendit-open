<template>
  <div class="space-y-2">
    <Label :for="inputId" class="text-sm font-medium text-foreground">
      {{ label }}
      <span v-if="required" class="text-red-500 text-xs">*</span>
    </Label>

    <!-- Tag Input -->
    <div class="relative">
      <TransitionGroup name="tag-list" tag="div"
        class="flex flex-wrap gap-2 p-2 min-h-10.5 border border-border rounded-md bg-background focus-within:ring-2 focus-within:ring-ring focus-within:border-transparent transition-all duration-200">
        <!-- Selected Tags -->
        <div v-for="tag in selectedTags" :key="tag.id || tag.name"
          class="inline-flex items-center gap-1 px-2 py-1 bg-primary/10 text-primary rounded-sm text-sm transition-all duration-200">
          <span>{{ tag.name }}</span>
          <button type="button" @click="removeTag(tag)"
            class="ml-1 text-primary/60 hover:text-primary focus:outline-none focus:ring-2 focus:ring-primary/50 rounded-sm"
            :aria-label="`移除标签 ${tag.name}`">
            <X class="w-3 h-3" />
          </button>
        </div>

        <!-- Input Field -->
        <input :key="'input-element'" :id="inputId" ref="inputRef" v-model="inputValue" type="text" role="combobox"
          aria-autocomplete="list" :aria-expanded="showSuggestions" :aria-controls="listboxId"
          :aria-activedescendant="activeDescendantId" :aria-describedby="helpText ? helpTextId : undefined"
          :placeholder="placeholder" class="flex-1 min-w-30 outline-none bg-transparent text-sm" @input="handleInput"
          @keydown="handleKeydown" @focus="showSuggestions = true" @blur="handleBlur" />
      </TransitionGroup>

      <!-- Loading Indicator -->
      <div v-if="isLoading" class="absolute right-3 top-3">
        <div class="animate-spin rounded-full h-4 w-4 border border-primary border-t-transparent"></div>
      </div>
    </div>

    <!-- Suggestions Dropdown -->
    <div v-if="showSuggestions && (suggestions.length > 0 || popularTags.length > 0)" class="relative z-50">
      <div :id="listboxId" role="listbox" ref="suggestionsListRef"
        class="absolute top-0 w-full bg-background border border-border rounded-md shadow-lg max-h-60 overflow-y-auto">
        <!-- Search Results -->
        <div v-if="suggestions.length > 0" class="p-1">
          <div class="px-2 py-1 text-xs text-muted-foreground font-medium" role="presentation">搜索结果</div>
          <button v-for="(tag, index) in suggestions" :key="tag.id" :id="`${listboxId}-option-${index}`" role="option"
            :aria-selected="activeIndex === index" type="button" @mousedown="selectSuggestion(tag)"
            class="w-full text-left px-2 py-1.5 rounded-sm text-sm flex items-center justify-between transition-colors"
            :class="[activeIndex === index ? 'bg-accent text-accent-foreground' : 'hover:bg-accent hover:text-accent-foreground']">
            <div class="flex items-center gap-2">
              <div v-if="tag.color" class="w-3 h-3 rounded-full" :style="{ backgroundColor: tag.color }"></div>
              <span>{{ tag.name }}</span>
            </div>
            <span class="text-xs text-muted-foreground">{{ tag.usage_count }} 使用</span>
          </button>
        </div>

        <!-- Popular Tags -->
        <div v-if="popularTags.length > 0 && !inputValue" class="p-1 border-t border-border">
          <div class="px-2 py-1 text-xs text-muted-foreground font-medium" role="presentation">热门标签</div>
          <button v-for="(tag, index) in popularTags.slice(0, 5)" :key="tag.id" :id="`${listboxId}-option-${index}`"
            role="option" :aria-selected="activeIndex === index" type="button" @mousedown="selectSuggestion(tag)"
            class="w-full text-left px-2 py-1.5 rounded-sm text-sm flex items-center justify-between transition-colors"
            :class="[activeIndex === index ? 'bg-accent text-accent-foreground' : 'hover:bg-accent hover:text-accent-foreground']">
            <div class="flex items-center gap-2">
              <div v-if="tag.color" class="w-3 h-3 rounded-full" :style="{ backgroundColor: tag.color }"></div>
              <span>{{ tag.name }}</span>
            </div>
            <span class="text-xs text-muted-foreground">{{ tag.usage_count }} 使用</span>
          </button>
        </div>

        <!-- Create New Tag Option -->
        <div v-if="canCreateTag" class="p-1 border-t border-border">
          <button type="button" :id="`${listboxId}-option-${suggestions.length}`" role="option"
            :aria-selected="activeIndex === suggestions.length" @mousedown="createNewTag"
            class="w-full text-left px-2 py-1.5 rounded-sm text-sm flex items-center gap-2 transition-colors"
            :class="[activeIndex === suggestions.length ? 'bg-accent text-accent-foreground' : 'hover:bg-accent hover:text-accent-foreground']">
            <Plus class="w-3 h-3" />
            <span>创建标签 "{{ inputValue }}"</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Help Text -->
    <p v-if="helpText" :id="helpTextId" class="text-xs text-muted-foreground">{{ helpText }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { X, Plus } from 'lucide-vue-next'
import { Label } from '@/components/ui/label'
import { toast } from 'vue-sonner'
import { useTagInput } from '@/composables/useTagInput'
import type { Tag } from '@/types/api'

interface Props {
  modelValue: Tag[]
  label?: string
  placeholder?: string
  helpText?: string
  required?: boolean
  maxTags?: number
}

interface Emits {
  (e: 'update:modelValue', value: Tag[]): void
}

const props = withDefaults(defineProps<Props>(), {
  label: '标签',
  placeholder: '输入标签名称...',
  helpText: '按回车或逗号添加标签，最多10个标签',
  required: false,
  maxTags: 10
})

const emit = defineEmits<Emits>()

// Generate unique IDs for accessibility
const uniqueId = Math.random().toString(36).substring(2, 9)
const inputId = `tag-input-${uniqueId}`
const listboxId = `tag-listbox-${uniqueId}`
const helpTextId = `tag-help-${uniqueId}`

const inputRef = ref<HTMLInputElement>()
const suggestionsListRef = ref<HTMLElement>()
const inputValue = ref('')
const showSuggestions = ref(false)
const searchTimeout = ref<NodeJS.Timeout>()
const activeIndex = ref(-1)

// 使用 composable 代替直接 API 调用
const tagInput = useTagInput()
const { suggestions, popularTags, isLoading } = tagInput

const selectedTags = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

const canCreateTag = computed(() => {
  return inputValue.value && !suggestions.value.some(tag => tag.name.toLowerCase() === inputValue.value.toLowerCase())
})

const totalNavItems = computed(() => {
  if (!inputValue.value) {
    return Math.min(popularTags.value.length, 5)
  }
  return suggestions.value.length + (canCreateTag.value ? 1 : 0)
})

// Calculate the ID of the currently active option for aria-activedescendant
const activeDescendantId = computed(() => {
  if (!showSuggestions.value || activeIndex.value === -1) return undefined
  return `${listboxId}-option-${activeIndex.value}`
})

// 搜索标签（通过 composable）
const searchTags = async (query: string) => {
  await tagInput.searchTags(query, selectedTags.value)
  activeIndex.value = -1
}

// 处理输入
const handleInput = () => {
  // 清除之前的搜索定时器
  if (searchTimeout.value) {
    clearTimeout(searchTimeout.value)
  }

  // 设置新的搜索定时器（防抖）
  searchTimeout.value = setTimeout(() => {
    searchTags(inputValue.value)
  }, 300)
}

const scrollToActive = () => {
  nextTick(() => {
    if (!suggestionsListRef.value) return
    const activeEl = suggestionsListRef.value.querySelector('.bg-accent')
    if (activeEl) {
      activeEl.scrollIntoView({ block: 'nearest' })
    }
  })
}

// 处理键盘事件
const handleKeydown = (event: KeyboardEvent) => {
  switch (event.key) {
    case 'ArrowDown':
      event.preventDefault()
      if (!showSuggestions.value) {
        showSuggestions.value = true
        activeIndex.value = 0
      } else {
        activeIndex.value = (activeIndex.value + 1) % totalNavItems.value
      }
      scrollToActive()
      break
    case 'ArrowUp':
      event.preventDefault()
      if (!showSuggestions.value) {
        showSuggestions.value = true
        activeIndex.value = totalNavItems.value - 1
      } else {
        activeIndex.value = (activeIndex.value - 1 + totalNavItems.value) % totalNavItems.value
      }
      scrollToActive()
      break
    case 'Enter':
      if (showSuggestions.value && activeIndex.value !== -1) {
        event.preventDefault()
        selectActiveItem()
        return
      }
      // 如果没有激活的建议项，则尝试添加输入框中的内容
      event.preventDefault()
      addTagFromInput()
      break
    case ',':
    case '，':
      event.preventDefault()
      addTagFromInput()
      break
    case 'Backspace':
      if (!inputValue.value && selectedTags.value.length > 0) {
        removeTag(selectedTags.value[selectedTags.value.length - 1]!)
      }
      break
    case 'Escape':
      showSuggestions.value = false
      activeIndex.value = -1
      inputRef.value?.blur()
      break
  }
}

const selectActiveItem = () => {
  if (!inputValue.value) {
    // 热门标签
    const tag = popularTags.value[activeIndex.value]
    if (tag) selectSuggestion(tag)
  } else {
    // 搜索结果或创建
    if (activeIndex.value < suggestions.value.length) {
      selectSuggestion(suggestions.value[activeIndex.value]!)
    } else {
      createNewTag()
    }
  }
}

// 从输入框添加标签
const addTagFromInput = () => {
  const tagName = inputValue.value.trim()
  if (!tagName) return

  // 检查是否已存在
  if (selectedTags.value.some(tag => tag.name.toLowerCase() === tagName.toLowerCase())) {
    toast.error('标签已存在')
    return
  }

  // 检查数量限制
  if (selectedTags.value.length >= props.maxTags) {
    toast.error(`最多只能添加${props.maxTags}个标签`)
    return
  }

  // 检查长度限制
  if (tagName.length > 20) {
    toast.error('标签名称不能超过20个字符')
    return
  }

  // 创建新标签对象
  const newTag: Tag = {
    id: 0, // 临时ID，创建时会被服务器分配
    name: tagName,
    usage_count: 0
  }

  selectedTags.value = [...selectedTags.value, newTag]
  inputValue.value = ''
  showSuggestions.value = false
  activeIndex.value = -1
}

// 从建议中选择标签
const selectSuggestion = (tag: Tag) => {
  if (selectedTags.value.length >= props.maxTags) {
    toast.error(`最多只能添加${props.maxTags}个标签`)
    return
  }

  if (!selectedTags.value.some(selected => selected.name === tag.name)) {
    selectedTags.value = [...selectedTags.value, tag]
  }

  inputValue.value = ''
  showSuggestions.value = false
  activeIndex.value = -1
  inputRef.value?.focus()
}

// 创建新标签（通过 composable）
const createNewTag = async () => {
  const tagName = inputValue.value.trim()
  if (!tagName) return

  const createdTag = await tagInput.createTag(tagName)
  if (createdTag) {
    selectSuggestion(createdTag)
    toast.success('标签创建成功')
  } else {
    // 如果创建失败，尝试搜索并添加
    await searchTags(tagName)
    const existingTag = suggestions.value.find(tag =>
      tag.name.toLowerCase() === tagName.toLowerCase()
    )
    if (existingTag) {
      selectSuggestion(existingTag)
    } else {
      addTagFromInput()
    }
  }
}

// 移除标签
const removeTag = (tagToRemove: Tag) => {
  selectedTags.value = selectedTags.value.filter(tag => tag !== tagToRemove)
}

// 处理失去焦点
const handleBlur = () => {
  // 延迟隐藏建议，以便点击建议项
  setTimeout(() => {
    showSuggestions.value = false
    activeIndex.value = -1
  }, 200)
}

// 监听外部变化
watch(() => props.modelValue, (newValue) => {
  // 如果外部变化，更新本地状态
  selectedTags.value = newValue
}, { deep: true })

// 组件挂载时加载热门标签
onMounted(() => {
  tagInput.loadPopularTags()
})
</script>

<style scoped>
/* 标签列表动画 */
.tag-list-enter-active,
.tag-list-leave-active {
  transition: all 0.2s ease;
}

.tag-list-enter-from,
.tag-list-leave-to {
  opacity: 0;
  transform: scale(0.9);
}

.tag-list-move {
  transition: transform 0.2s ease;
}
</style>