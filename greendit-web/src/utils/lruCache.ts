/**
 * LRU (Least Recently Used) 缓存实现
 * 当缓存达到最大容量时，自动移除最久未使用的项
 */

export interface LRUCacheOptions {
  /**
   * 缓存的最大项数
   */
  maxSize: number

  /**
   * 缓存项的TTL (Time To Live)，单位：毫秒
   * 如果不设置，缓存项永不过期（除非被LRU策略移除）
   */
  ttl?: number

  /**
   * 当缓存项被移除时的回调函数
   */
  onEvict?: (key: string, value: any) => void
}

interface CacheEntry<T> {
  value: T
  lastAccessTime: number
  expiresAt?: number
}

/**
 * LRU 缓存类
 * 使用 Map 保持插入顺序，最近访问的项会被移到末尾
 */
export class LRUCache<T = any> {
  private cache: Map<string, CacheEntry<T>>
  private maxSize: number
  private ttl?: number
  private onEvict?: (key: string, value: T) => void

  constructor(options: LRUCacheOptions) {
    this.cache = new Map()
    this.maxSize = options.maxSize
    this.ttl = options.ttl
    this.onEvict = options.onEvict
  }

  /**
   * 获取缓存项
   * 如果项存在且未过期，更新访问时间并返回值
   */
  get(key: string): T | undefined {
    const entry = this.cache.get(key)

    if (!entry) {
      return undefined
    }

    // 检查是否过期
    if (entry.expiresAt && Date.now() > entry.expiresAt) {
      this.cache.delete(key)
      if (this.onEvict) {
        this.onEvict(key, entry.value)
      }
      return undefined
    }

    // 更新访问时间并移到末尾（表示最近使用）
    entry.lastAccessTime = Date.now()
    this.cache.delete(key)
    this.cache.set(key, entry)

    return entry.value
  }

  /**
   * 设置缓存项
   * 如果缓存已满，移除最久未使用的项
   */
  set(key: string, value: T): void {
    // 如果键已存在，先删除旧的（这样重新插入会把它放到末尾）
    if (this.cache.has(key)) {
      this.cache.delete(key)
    }

    // 如果缓存已满，移除最旧的项（Map的第一个项）
    if (this.cache.size >= this.maxSize) {
      const firstKey = this.cache.keys().next().value
      if (firstKey !== undefined) {
        const evictedEntry = this.cache.get(firstKey)
        this.cache.delete(firstKey)

        if (this.onEvict && evictedEntry) {
          this.onEvict(firstKey, evictedEntry.value)
        }
      }
    }

    // 添加新项
    const entry: CacheEntry<T> = {
      value,
      lastAccessTime: Date.now(),
      expiresAt: this.ttl ? Date.now() + this.ttl : undefined,
    }

    this.cache.set(key, entry)
  }

  /**
   * 检查键是否存在且未过期
   */
  has(key: string): boolean {
    const entry = this.cache.get(key)

    if (!entry) {
      return false
    }

    // 检查是否过期
    if (entry.expiresAt && Date.now() > entry.expiresAt) {
      this.cache.delete(key)
      if (this.onEvict) {
        this.onEvict(key, entry.value)
      }
      return false
    }

    return true
  }

  /**
   * 删除指定的缓存项
   */
  delete(key: string): boolean {
    const entry = this.cache.get(key)
    const deleted = this.cache.delete(key)

    if (deleted && this.onEvict && entry) {
      this.onEvict(key, entry.value)
    }

    return deleted
  }

  /**
   * 清空所有缓存
   */
  clear(): void {
    if (this.onEvict) {
      for (const [key, entry] of this.cache.entries()) {
        this.onEvict(key, entry.value)
      }
    }

    this.cache.clear()
  }

  /**
   * 获取缓存的当前大小
   */
  get size(): number {
    return this.cache.size
  }

  /**
   * 获取所有缓存的键
   */
  keys(): IterableIterator<string> {
    return this.cache.keys()
  }

  /**
   * 获取所有缓存的值
   */
  values(): T[] {
    return Array.from(this.cache.values()).map(entry => entry.value)
  }

  /**
   * 清理过期的缓存项
   * 建议定期调用此方法（例如每分钟一次）
   */
  cleanExpired(): number {
    let cleanedCount = 0
    const now = Date.now()

    for (const [key, entry] of this.cache.entries()) {
      if (entry.expiresAt && now > entry.expiresAt) {
        this.cache.delete(key)
        if (this.onEvict) {
          this.onEvict(key, entry.value)
        }
        cleanedCount++
      }
    }

    return cleanedCount
  }

  /**
   * 获取缓存统计信息
   */
  getStats(): {
    size: number
    maxSize: number
    oldestAccessTime: number | null
    newestAccessTime: number | null
  } {
    const entries = Array.from(this.cache.values())
    const accessTimes = entries.map(e => e.lastAccessTime)

    return {
      size: this.cache.size,
      maxSize: this.maxSize,
      oldestAccessTime: accessTimes.length > 0 ? Math.min(...accessTimes) : null,
      newestAccessTime: accessTimes.length > 0 ? Math.max(...accessTimes) : null,
    }
  }

  /**
   * 更新缓存的最大容量
   * 如果新容量小于当前大小，会移除最旧的项直到满足容量要求
   */
  setMaxSize(newMaxSize: number): void {
    this.maxSize = newMaxSize

    // 如果当前大小超过新的最大容量，移除最旧的项
    while (this.cache.size > this.maxSize) {
      const firstKey = this.cache.keys().next().value
      if (firstKey !== undefined) {
        const evictedEntry = this.cache.get(firstKey)
        this.cache.delete(firstKey)

        if (this.onEvict && evictedEntry) {
          this.onEvict(firstKey, evictedEntry.value)
        }
      }
    }
  }

  /**
   * 更新 TTL
   */
  setTTL(newTTL: number | undefined): void {
    this.ttl = newTTL
  }
}

/**
 * 创建一个 LRU 缓存实例的快捷函数
 */
export function createLRUCache<T = any>(options: LRUCacheOptions): LRUCache<T> {
  return new LRUCache<T>(options)
}
