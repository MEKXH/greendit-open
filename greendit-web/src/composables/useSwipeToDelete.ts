import { ref, type Ref } from 'vue'
import type { ComponentPublicInstance } from 'vue'

export interface SwipeToDeleteOptions {
  threshold?: number
  maxDistance?: number
  onDelete?: (id: number) => void
}

export function useSwipeToDelete(options: SwipeToDeleteOptions = {}) {
  const {
    threshold = 60,
    maxDistance = 100,
    onDelete
  } = options

  // 触摸状态
  const touchStartX = ref(0)
  const touchStartY = ref(0)
  const touchCurrentX = ref(0)
  const isSwiping = ref(false)
  const isSwipeBlocked = ref(false)
  const activeItemId = ref<number | null>(null)

  // DOM 引用管理
  const deleteButtonRefs = ref<Record<number, HTMLElement | null>>({})
  const itemRefs = ref<Record<number, HTMLElement | null>>({})

  // 设置引用
  const setDeleteButtonRef = (el: Element | ComponentPublicInstance | null, id: number) => {
    if (el) {
      const element = (el as any).$el || el
      deleteButtonRefs.value[id] = element as HTMLElement
    }
  }

  const setItemRef = (el: Element | ComponentPublicInstance | null, id: number) => {
    if (el) {
      const element = (el as any).$el || el
      itemRefs.value[id] = element as HTMLElement
    }
  }

  // 重置其他项的滑动状态
  const resetOtherItemsSwipe = (currentId: number) => {
    Object.keys(itemRefs.value).forEach(id => {
      const itemId = parseInt(id)
      if (itemId !== currentId) {
        const element = itemRefs.value[itemId]
        const deleteButton = deleteButtonRefs.value[itemId]

        if (element && deleteButton) {
          element.style.transform = 'translateX(0)'
          element.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1)'
          deleteButton.style.transform = `translateX(${maxDistance}px)`
          deleteButton.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.3s cubic-bezier(0.4, 0, 0.2, 1)'
          deleteButton.style.opacity = '0'
        }
      }
    })
  }

  // 重置所有滑动状态
  const resetAllSwipeStates = () => {
    Object.values(itemRefs.value).forEach(element => {
      if (element) {
        element.style.transform = 'translateX(0)'
        element.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1)'
      }
    })

    Object.values(deleteButtonRefs.value).forEach(element => {
      if (element) {
        element.style.transform = `translateX(${maxDistance}px)`
        element.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.3s cubic-bezier(0.4, 0, 0.2, 1)'
        element.style.opacity = '0'
      }
    })
  }

  // 触摸事件处理
  const handleTouchStart = (e: TouchEvent, id: number) => {
    resetOtherItemsSwipe(id)

    touchStartX.value = e.touches[0]!.clientX
    touchStartY.value = e.touches[0]!.clientY
    touchCurrentX.value = e.touches[0]!.clientX
    isSwiping.value = false
    isSwipeBlocked.value = false
    activeItemId.value = id

    // 移除过渡动画
    const itemElement = itemRefs.value[id]
    const deleteButton = deleteButtonRefs.value[id]
    if (itemElement && deleteButton) {
      itemElement.style.transition = 'none'
      deleteButton.style.transition = 'none'
    }
  }

  const handleTouchMove = (e: TouchEvent, id: number) => {
    if (!touchStartX.value || !touchStartY.value || isSwipeBlocked.value) return

    const touchX = e.touches[0]!.clientX
    const touchY = e.touches[0]!.clientY
    const diffX = touchStartX.value - touchX
    const diffY = Math.abs(touchStartY.value - touchY)

    // 垂直滑动过多时阻止水平滑动
    if (diffY > 20 && Math.abs(diffX) < diffY) {
      isSwipeBlocked.value = true
      return
    }

    // 判断是否为水平滑动
    if (Math.abs(diffX) > Math.abs(diffY) && Math.abs(diffX) > 5) {
      isSwiping.value = true
      e.preventDefault()

      touchCurrentX.value = touchX

      const itemElement = itemRefs.value[id]
      const deleteButton = deleteButtonRefs.value[id]

      if (itemElement && deleteButton) {
        // 限制滑动距离
        const translateX = Math.max(0, Math.min(diffX, maxDistance))

        // 添加阻力效果
        let actualTranslateX = translateX
        if (translateX > threshold) {
          const excess = translateX - threshold
          actualTranslateX = threshold + excess * 0.3
        }

        // 更新元素位置
        itemElement.style.transform = `translateX(-${actualTranslateX}px)`

        const buttonOpacity = Math.min(translateX / 30, 1)
        const buttonTranslateX = Math.max(0, maxDistance - translateX)

        deleteButton.style.transform = `translateX(${buttonTranslateX}px)`
        deleteButton.style.opacity = buttonOpacity.toString()
      }
    }
  }

  const handleTouchEnd = (e: TouchEvent, id: number) => {
    if (isSwiping.value && touchStartX.value && !isSwipeBlocked.value) {
      const touchX = e.changedTouches[0]!.clientX
      const diffX = touchStartX.value - touchX

      const itemElement = itemRefs.value[id]
      const deleteButton = deleteButtonRefs.value[id]

      if (itemElement && deleteButton) {
        // 恢复过渡动画
        itemElement.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1)'
        deleteButton.style.transition = 'transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), opacity 0.3s cubic-bezier(0.4, 0, 0.2, 1)'

        if (diffX > threshold) {
          // 保持打开状态
          itemElement.style.transform = `translateX(-${maxDistance}px)`
          deleteButton.style.transform = 'translateX(0)'
          deleteButton.style.opacity = '1'
        } else {
          // 关闭
          itemElement.style.transform = 'translateX(0)'
          deleteButton.style.transform = `translateX(${maxDistance}px)`
          deleteButton.style.opacity = '0'
        }
      }
    }

    // 重置触摸数据
    touchStartX.value = 0
    touchStartY.value = 0
    touchCurrentX.value = 0
    isSwiping.value = false
    isSwipeBlocked.value = false
    activeItemId.value = null
  }

  const handleDeleteClick = (id: number) => {
    onDelete?.(id)
    resetAllSwipeStates()
  }

  return {
    // 状态
    isSwiping: isSwiping as Ref<boolean>,
    activeItemId: activeItemId as Ref<number | null>,

    // 引用设置
    setDeleteButtonRef,
    setItemRef,

    // 事件处理
    handleTouchStart,
    handleTouchMove,
    handleTouchEnd,
    handleDeleteClick,

    // 工具方法
    resetAllSwipeStates
  }
}