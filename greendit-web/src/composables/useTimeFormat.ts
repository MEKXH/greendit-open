export function useTimeFormat() {
  const formatTime = (timestamp: string | number) => {
    let date: Date

    if (typeof timestamp === 'string') {
      // ISO字符串格式
      date = new Date(timestamp)
    } else {
      // 13位毫秒级时间戳
      date = new Date(timestamp)
    }

    const now = new Date()

    // 检查日期是否有效
    if (isNaN(date.getTime())) {
      return '无效时间'
    }

    // 检查日期是否合理（在1970年之后）
    if (date.getFullYear() < 1970) {
      return '无效时间'
    }

    const diff = now.getTime() - date.getTime()

    // 今天显示时间，昨天及以前显示日期+时间
    if (diff < 24 * 60 * 60 * 1000 && date.getDate() === now.getDate() && date.getMonth() === now.getMonth() && date.getFullYear() === now.getFullYear()) {
      const timeString = date.toLocaleTimeString('zh-CN', {
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
      })
      return timeString
    } else {
      const dateString = date.toLocaleDateString('zh-CN', {
        month: 'numeric',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
      })
      return dateString
    }
  }

  return {
    formatTime
  }
}