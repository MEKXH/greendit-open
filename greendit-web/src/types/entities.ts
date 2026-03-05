/**
 * 实体类型定义
 * 定义应用中使用的核心数据结构
 */

// =================== 用户相关类型 ===================

/**
 * 用户实体
 * 应用内部使用的用户数据结构
 */
export interface User {
  id: number
  username: string
  email?: string
  avatar?: string
  bio?: string
  karma: number
  online_status?: boolean
  created_at?: string
  is_verified?: boolean
  role?: string

  // 个人信息字段（根据隐私设置过滤）
  fullName?: string
  age?: number
  gender?: string
  address?: string
  birthday?: string
  website?: string
  occupation?: string
  interests?: string

  // 隐私设置
  privacy_settings?: PrivacySettings
}

/**
 * 通知偏好设置
 */
export interface NotificationPreferences {
  email_notifications: boolean
  push_notifications: boolean
  message_notifications: boolean
}

// =================== 隐私设置 ===================

/**
 * 隐私设置
 */
export interface PrivacySettings {
  // 个人信息可见性
  is_profile_public: boolean
  show_bio: boolean
  show_online_status: boolean
  show_email: boolean
  show_created_at: boolean

  // 个人详细信息
  show_age?: boolean
  show_gender?: boolean
  show_address?: boolean
  show_birthday?: boolean
  show_website?: boolean
  show_occupation?: boolean
  show_interests?: boolean

  // 内容可见性
  is_posts_public: boolean
  is_comments_public: boolean
  is_saved_posts_public: boolean

  // 交互设置
  is_vote_history_public: boolean
  allow_private_messages: boolean
}

// =================== 内容块相关类型 ===================

export interface ContentBlock {
  id?: number
  order: number
  type: 'text' | 'image' | 'video' | 'link' | 'poll' | 'code' | 'quote'
  content?: string
  url?: string
  title?: string
}

// =================== 帖子相关类型 ===================

/**
 * 帖子过滤器
 */
export interface PostFilters {
  community?: string
  sort?: 'hot' | 'new' | 'top' | 'rising'
  time_range?: 'hour' | 'day' | 'week' | 'month' | 'year' | 'all'
  tag?: string
  author?: string
}

/**
 * 帖子实体
 */
export interface Post {
  id: number
  title: string
  content: string // 兼容旧字段，实际使用summary
  summary?: string // 新API使用summary
  contentBlocks?: ContentBlock[]
  user: User
  community?: Community
  created_at: string
  updated_at?: string
  vote_count: number // 兼容旧字段
  score: number // 新API使用score，必须存在
  comment_count: number
  view_count: number // 必须存在，避免模板报错
  user_vote?: number // 当前用户的投票: 1(赞), -1(踩), 0(未投票)
  upvotes?: number
  downvotes?: number
  is_saved?: boolean // 是否已收藏
  is_pinned?: boolean
  image_url?: string
  tags?: string[] | { id: number; name: string; color?: string; usage_count?: number }[]
  status?: string
}

// =================== 评论相关类型 ===================

/**
 * 评论实体
 */
export interface Comment {
  id: number
  content: string
  user: User
  post_id: number
  post?: PostSummary
  parent_id?: number
  created_at: string
  updated_at?: string
  score: number
  depth: number
  upvotes: number
  downvotes: number
  children_count: number
  vote_count: number
  user_vote?: number
  is_edited: boolean
  is_deleted: boolean
  replies?: Comment[]
  children?: Comment[]
}

/**
 * 帖子摘要
 */
export interface PostSummary {
  id: number
  title: string
}

// =================== 社区相关类型 ===================

/**
 * 社区实体
 */
export interface Community {
  id: number
  name: string // URL标识符
  title: string // 显示名称
  display_name: string // 兼容旧字段
  description: string
  icon?: string
  banner?: string

  // 管理
  category?: string
  language?: string
  rules?: string
  guidelines?: string

  // 统计
  subscribers: number // 订阅者数量
  member_count?: number // 兼容旧字段
  post_count?: number

  // 状态标志
  is_private: boolean
  is_archived?: boolean
  require_approval?: boolean
  is_subscribed?: boolean // 当前用户是否已订阅

  // 所有权
  owner_id: number
  creator?: User // 兼容旧字段

  // 时间戳
  created_at: string
  updated_at?: string
}

// =================== 消息相关类型 ===================

/**
 * 私信实体
 */
export interface Message {
  id: number
  sender: User
  receiver: User
  content: string
  is_read: boolean
  is_revoked?: boolean
  created_at: string
  updated_at?: string
  conversationId?: number
}

/**
 * 对话实体
 */
export interface Conversation {
  id: number
  participants: User[]
  user: User
  last_message: Message
  unread_count: number
  created_at?: string
  updated_at?: string
}

// =================== 通知相关类型 ===================

/**
 * 通知类型（前端展示用，与 api.ts 中的 NotificationType 对应后端类型）
 */
export type FrontendNotificationType =
  | 'post_vote'
  | 'comment_vote'
  | 'post_comment'
  | 'comment_reply'
  | 'user_follow'
  | 'system'

/**
 * 通知实体
 */
export interface Notification {
  id: number
  type: FrontendNotificationType
  actor?: User
  target_post?: Post
  target_comment?: Comment
  message: string
  is_read: boolean
  created_at: string
}