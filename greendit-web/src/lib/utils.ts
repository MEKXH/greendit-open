import type { ClassValue } from "clsx"
import { clsx } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatRelativeTime(date: string | Date): string {
  const now = new Date()
  const targetDate = new Date(date)
  const diff = now.getTime() - targetDate.getTime()

  const minute = 60 * 1000
  const hour = minute * 60
  const day = hour * 24
  const week = day * 7
  const month = day * 30
  const year = day * 365

  if (diff < minute) {
    return '刚刚'
  } else if (diff < hour) {
    const minutes = Math.floor(diff / minute)
    return `${minutes} 分钟前`
  } else if (diff < day) {
    const hours = Math.floor(diff / hour)
    return `${hours} 小时前`
  } else if (diff < week) {
    const days = Math.floor(diff / day)
    return `${days} 天前`
  } else if (diff < month) {
    const weeks = Math.floor(diff / week)
    return `${weeks} 周前`
  } else if (diff < year) {
    const months = Math.floor(diff / month)
    return `${months} 个月前`
  } else {
    const years = Math.floor(diff / year)
    return `${years} 年前`
  }
}

export function formatFullDate(date: string | Date): string {
  return new Date(date).toLocaleString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function formatVotes(votes: number | undefined | null): string {
  if (votes === undefined || votes === null) {
    return '0'
  }
  if (Math.abs(votes) >= 1000) {
    return (votes / 1000).toFixed(1) + 'k'
  }
  return votes.toString()
}

export function formatViewCount(viewCount: number | undefined | null): string {
  if (viewCount === undefined || viewCount === null) {
    return ''
  }
  if (viewCount >= 1000000) {
    return (viewCount / 1000000).toFixed(1) + 'M'
  }
  if (viewCount >= 1000) {
    return (viewCount / 1000).toFixed(1) + 'k'
  }
  return viewCount.toString()
}
