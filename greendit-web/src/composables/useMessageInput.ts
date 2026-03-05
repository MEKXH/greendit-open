import { ref, nextTick } from 'vue'

// 创建防抖函数
function debounce<T extends (...args: any[]) => any>(func: T, delay: number): T {
  let timeoutId: NodeJS.Timeout
  return ((...args: any[]) => {
    clearTimeout(timeoutId)
    timeoutId = setTimeout(() => func(...args), delay)
  }) as T
}

export function useMessageInput() {
  const newMessage = ref('')
  const messageInput = ref<HTMLTextAreaElement>()

  const handleKeyDown = (event: KeyboardEvent, onSend: () => void) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      onSend()
    }
  }

  const adjustTextareaHeight = () => {
    const textarea = messageInput.value
    if (!textarea || !textarea.style) {
      return
    }

    try {
      // 确保元素已经渲染
      if (textarea.offsetHeight === 0) {
        return
      }

      // 重置高度
      textarea.style.height = 'auto'

      // 计算新高度
      const scrollHeight = textarea.scrollHeight
      const maxHeight = 128 // max-h-32 = 8rem = 128px
      const newHeight = Math.min(scrollHeight, maxHeight)

      // 设置新高度
      textarea.style.height = `${newHeight}px`
    } catch (error) {
      // Silently fail for height adjustment
    }
  }

  // 创建防抖版本的高度调整函数
  const debouncedAdjustHeight = debounce(adjustTextareaHeight, 100)

  const resetInput = async () => {
    newMessage.value = ''
    await nextTick()
    if (messageInput.value && messageInput.value.style) {
      messageInput.value.style.height = 'auto'
    }
  }

  const focusInput = () => {
    nextTick(() => {
      if (messageInput.value && typeof messageInput.value.focus === 'function') {
        messageInput.value.focus()
      }
    })
  }

  return {
    newMessage,
    messageInput,
    handleKeyDown,
    adjustTextareaHeight: debouncedAdjustHeight, // 使用防抖版本
    resetInput,
    focusInput
  }
}