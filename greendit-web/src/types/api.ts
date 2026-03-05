/**
 * API 响应和请求类型定义
 * 基于后端 DTO 定义
 */

// =================== 通用响应类型 ===================

/**
 * 统一API响应格式
 */
export interface ApiResponse<T = any> {
  code: number
  message: string
  data?: T
  error?: any
}

/**
 * 分页信息
 */
export interface Pagination {
  page: number
  page_size: number
  total: number
  total_pages: number
  has_next: boolean
  has_prev: boolean
  next_cursor?: string
}

/**
 * 分页响应格式
 */
export interface PaginatedResponse<T = any> {
  code: number
  message: string
  data: T
  pagination?: Pagination
  error?: any
}

/**
 * 对话API响应格式（嵌套结构）
 */
export interface ConversationApiResponse {
  code: number
  message: string
  data: {
    data: MessageResponse[]
    pagination: Pagination
  }
}

// =================== 认证相关类型 ===================

/**
 * 登录请求
 */
export interface LoginRequest {
  username: string
  password: string
}

/**
 * 注册请求
 */
export interface RegisterRequest {
  username: string
  email: string
  password: string

  // 可选个人信息字段
  age?: number
  gender?: string
  address?: string
  birthday?: string
  website?: string
  occupation?: string
  interests?: string
}

/**
 * 刷新Token请求
 */
export interface RefreshTokenRequest {
  refresh_token: string
}

/**
 * 用户DTO - 后端返回的用户信息
 */
export interface UserDTO {
  id: number
  username: string
  email?: string
  avatar?: string
  bio?: string
  karma: number
  online_status?: boolean
  created_at?: string

  // 个人信息字段（根据隐私设置过滤）
  age?: number
  gender?: string
  address?: string
  birthday?: string
  website?: string
  occupation?: string
  interests?: string

  // 隐私设置
  privacy_settings?: PrivacySettingsDTO
}

/**
 * 认证响应 - 登录/注册后返回
 */
export interface AuthResponse {
  access_token: string
  refresh_token: string
  user: UserDTO
}

/**
 * 刷新Token响应
 */
export interface RefreshTokenResponse {
  access_token: string
}

// =================== 用户相关类型 ===================

/**
 * 更新用户资料请求
 */
export interface UpdateProfileRequest {
  avatar?: string
  bio?: string

  // 可选个人信息字段
  age?: number
  gender?: string
  address?: string
  birthday?: string
  website?: string
  occupation?: string
  interests?: string
}

/**
 * 更新隐私设置请求
 */
export interface UpdatePrivacySettingsRequest {
  // 个人信息可见性设置
  is_profile_public?: boolean
  show_bio?: boolean
  show_online_status?: boolean
  show_email?: boolean
  show_created_at?: boolean

  // 内容可见性设置
  is_posts_public?: boolean
  is_comments_public?: boolean
  is_saved_posts_public?: boolean

  // 交互和历史设置
  is_vote_history_public?: boolean
  allow_private_messages?: boolean

  // 个人详细信息可见性
  show_age?: boolean
  show_gender?: boolean
  show_address?: boolean
  show_birthday?: boolean
  show_website?: boolean
  show_occupation?: boolean
  show_interests?: boolean
}

/**
 * 隐私设置DTO（与 UpdatePrivacySettingsRequest 结构相同，但语义为读取）
 */
export type PrivacySettingsDTO = UpdatePrivacySettingsRequest

/**
 * 更新通知设置请求
 */
export interface UpdateNotificationSettingsRequest {
  comments?: boolean
  votes?: boolean
  messages?: boolean
}

/**
 * 修改密码请求
 */
export interface ChangePasswordRequest {
  current_password: string
  new_password: string
}

/**
 * 帖子收藏状态响应
 */
export interface PostSavedResponse {
  post_id: number
  is_saved: boolean
}

/**
 * 保存/收藏操作响应
 */
export interface SavePostResponse {
  post_id: number
  is_saved: boolean
}

/**
 * 取消收藏操作响应
 */
export interface UnsavePostResponse {
  post_id: number
  is_saved: boolean
}

/**
 * 关注响应
 */
export interface FollowResponse {
  is_following: boolean
  username: string
}

/**
 * 关注统计响应
 */
export interface FollowStatsResponse {
  followers_count: number
  following_count: number
}

// =================== 帖子相关类型 ===================

/**
 * 内容块类型
 */
export type ContentBlockType = 'text' | 'image' | 'video' | 'link' | 'poll' | 'code' | 'quote'

/**
 * 帖子状态
 */
export type PostStatus = 'published' | 'draft' | 'deleted' | 'hidden'

/**
 * 内容块请求
 */
export interface ContentBlockRequest {
  type: ContentBlockType
  order?: number
  content?: string
  url?: string
  title?: string
  metadata?: Record<string, any>
}

/**
 * 创建帖子请求
 */
export interface CreatePostRequest {
  title: string
  summary?: string
  content_blocks: ContentBlockRequest[]
  tags?: string[]
  community_id: number
}

/**
 * 更新帖子请求
 */
export interface UpdatePostRequest {
  title?: string
  summary?: string
  content_blocks?: ContentBlockRequest[]
  tags?: string[]
}

/**
 * 用户摘要DTO
 */
export interface UserSummaryDTO {
  id: number
  username: string
  avatar?: string
  karma: number
  is_verified: boolean
}

/**
 * 社区摘要DTO
 */
export interface CommunitySummaryDTO {
  id: number
  name: string
  description?: string
  subscribers: number
  is_private: boolean
}

/**
 * 标签DTO
 */
export interface TagDTO {
  id: number
  name: string
  color?: string
  description?: string
  usage_count: number
}

/**
 * 内容块DTO
 */
export interface ContentBlockDTO {
  id: number
  type: ContentBlockType
  order: number
  content?: string
  url?: string
  title?: string
  metadata?: Record<string, any>
}

/**
 * 帖子详情DTO
 */
export interface PostDetailDTO {
  id: number
  title: string
  summary?: string
  score: number
  view_count: number
  comment_count: number
  upvotes: number
  downvotes: number
  status: PostStatus
  is_pinned: boolean
  is_locked: boolean
  is_saved: boolean
  user_vote?: number
  user_id: number
  community_id: number
  created_at: string
  updated_at: string

  // 关联信息
  user?: UserSummaryDTO
  community?: CommunitySummaryDTO
  content_blocks?: ContentBlockDTO[]
  tags?: TagDTO[]
}

/**
 * 帖子列表项DTO
 */
export interface PostListItemDTO {
  id: number
  title: string
  summary?: string
  score: number
  view_count: number
  comment_count: number
  status: PostStatus
  is_pinned: boolean
  is_saved: boolean
  user_vote?: number
  user_id: number
  community_id: number
  created_at: string

  // 关联信息
  user?: UserSummaryDTO
  community?: CommunitySummaryDTO
  tags?: TagDTO[]
}

// =================== 投票相关类型 ===================

/**
 * 投票请求
 */
export interface VoteRequest {
  vote_type: -1 | 0 | 1  // -1: 踩, 0: 取消, 1: 赞
}

/**
 * 投票操作类型
 */
export type VoteActionType = 'created' | 'updated' | 'removed'

/**
 * 用户投票状态
 */
export type UserVoteStatus = 'none' | 'upvote' | 'downvote'

/**
 * 投票响应DTO
 */
export interface VoteResponseDTO {
  target_id: number
  target_type: 'post' | 'comment'
  score: number
  user_vote: number
  action: VoteActionType
  message: string
}

// =================== 查询参数类型 ===================

/**
 * 分页查询参数
 */
export interface PaginationParams {
  page?: number
  page_size?: number
}

/**
 * 排序参数
 */
export interface SortParams {
  sort_by?: 'hot' | 'new' | 'top' | 'controversial'
  time_range?: 'hour' | 'day' | 'week' | 'month' | 'year' | 'all'
}

/**
 * 帖子列表查询参数
 */
export interface PostListParams extends PaginationParams {
  // 排序参数（对应后端QueryParams）
  order_by?: string // 排序字段，如 "score", "created_at"
  order_direction?: 'asc' | 'desc' // 排序方向

  // 上升帖子特殊标识
  rising?: boolean // 标识是否为上升帖子请求

  // 兼容性参数（暂时保留）
  sort_by?: 'hot' | 'new' | 'top' | 'controversial'
  time_range?: 'hour' | 'day' | 'week' | 'month' | 'year' | 'all'

  // 筛选参数
  community?: string
  search?: string
  cursor?: string
}

/**
 * 评论列表查询参数
 */
export interface CommentListParams extends PaginationParams, SortParams { }

/**
 * 用户内容查询参数
 */
export interface UserContentParams extends PaginationParams, SortParams { }

// =================== 评论相关类型 ===================

/**
 * 创建评论请求
 */
export interface CreateCommentRequest {
  content: string
  parent_id?: number
}

/**
 * 更新评论请求
 */
export interface UpdateCommentRequest {
  content: string
}

/**
 * 评论DTO
 */
export interface CommentDTO {
  id: number
  content: string
  score: number
  depth: number
  upvotes: number
  downvotes: number
  children_count: number
  user_id: number
  post_id: number
  parent_id?: number
  is_edited: boolean
  is_deleted: boolean
  created_at: string
  updated_at: string

  // 关联信息
  user?: UserSummaryDTO
  post?: PostSummaryDTO
  children?: CommentDTO[]
  user_vote?: UserVoteStatus
}

/**
 * 帖子摘要DTO
 */
export interface PostSummaryDTO {
  id: number
  title: string
}

// =================== 社区相关类型 ===================

/**
 * 创建社区请求
 */
export interface CreateCommunityRequest {
  name: string // 1-50字符，唯一
  description: string // 必填
  rules?: string // 可选
  icon?: string    // 社区头像URL
  banner?: string  // 社区横幅URL
}

/**
 * 更新社区请求
 */
export interface UpdateCommunityRequest {
  title?: string
  description?: string
  rules?: string
  icon?: string
  banner?: string
}

/**
 * 社区DTO - 完整社区信息
 */
export interface CommunityDTO {
  // 基本字段
  id: number
  name: string // URL标识符
  title: string // 显示名称
  description: string

  // 外观
  icon?: string
  banner?: string

  // 管理
  category?: string
  language: string
  rules?: string
  guidelines?: string

  // 统计
  subscribers: number
  post_count: number

  // 状态标志
  is_private: boolean
  is_archived: boolean
  require_approval: boolean

  // 订阅状态（运行时填充）
  is_subscribed?: boolean

  // 所有权
  owner_id: number

  // 时间戳
  created_at: string
  updated_at: string

  // 关联关系（可选）
  user?: UserSummaryDTO
}

/**
 * 订阅社区请求
 */
export interface SubscribeCommunityRequest {
  notification_enabled?: boolean // 默认true
}

/**
 * 社区订阅响应
 */
export interface CommunitySubscriptionResponse {
  community_name: string
  is_subscribed: boolean
}

/**
 * 更新订阅设置请求
 */
export interface UpdateSubscriptionSettingsRequest {
  notification_enabled?: boolean
  mute_until?: string // RFC3339格式
}

/**
 * 订阅统计响应
 */
export interface SubscriptionStatsResponse {
  total_subscribers: number
  active_subscribers: number
}

/**
 * 社区列表查询参数
 */
export interface CommunityListParams extends PaginationParams {
  order_by?: string // 排序字段，如 "subscribers", "created_at"
  order_direction?: 'asc' | 'desc' // 排序方向
  search?: string // 搜索关键词
}

// =================== 标签相关类型 ===================

/**
 * 创建标签请求
 */
export interface CreateTagRequest {
  name: string
  color?: string
  description?: string
}

/**
 * 更新标签请求
 */
export interface UpdateTagRequest {
  name?: string
  color?: string
  description?: string
}

/**
 * 标签类型（用于前端统一）
 */
export interface Tag {
  id: number
  name: string
  color?: string
  description?: string
  usage_count: number
  created_at?: string
  updated_at?: string
}

// =================== 私信相关类型 ===================

/**
 * 发送私信请求
 */
export interface SendMessageRequest {
  recipient_id: number
  subject: string
  content: string
}

/**
 * 实时私信请求（WebSocket）
 */
export interface DirectMessageRequest {
  to_user_id: number
  content: string
  subject?: string
  message_type: string
}

/**
 * 批量私信操作请求
 */
export interface BulkMessageOperationRequest {
  message_ids: number[]
}

/**
 * 搜索私信请求
 */
export interface SearchMessagesRequest {
  query: string
  sender_id?: number
  recipient_id?: number
  is_read?: boolean
  page?: number
  page_size?: number
}

/**
 * 简化的用户信息（用于消息和会话）
 */
export interface MinimalUserInfo {
  id: number
  username: string
  avatar?: string
}

/**
 * 私信响应（带简化用户信息）
 */
export interface MessageResponse {
  id: number
  sender_id: number
  recipient_id: number
  subject: string
  content: string
  is_read: boolean
  is_delivered: boolean
  is_revoked: boolean
  created_at: string
  updated_at: string
  sender: MinimalUserInfo
  recipient: MinimalUserInfo
}

/**
 * 会话列表项响应（带简化用户信息）
 */
export interface ConversationListItem {
  id: number
  user1_id: number
  user2_id: number
  last_message_content: string
  last_message_time: string
  user1_unread_count: number
  user2_unread_count: number
  is_active: boolean
  created_at: string
  updated_at: string
  user1: MinimalUserInfo
  user2: MinimalUserInfo
}

/**
 * 在线用户信息
 */
export interface OnlineUserInfo {
  user_id: number
  username: string
  avatar?: string
}

/**
 * 在线用户响应
 */
export interface OnlineUsersResponse {
  online_users: OnlineUserInfo[]
  count: number
}

/**
 * 发送私信响应
 */
export interface SendMessageResponse {
  id: number
  subject: string
  content: string
  sender_id: number
  recipient_id: number
  is_read: boolean
  is_delivered: boolean
  created_at: string
  updated_at: string
}

/**
 * 撤回消息请求
 */
export interface RevokeMessageRequest {
  reason?: string
}

/**
 * 批量撤回消息请求
 */
export interface BatchRevokeMessageRequest {
  message_ids: number[]
  reason?: string
}

/**
 * 撤回消息响应
 */
export interface RevokeMessageResponse {
  message_id: number
  is_revoked: boolean
  revoked_at: string
  revoked_by: number
  revoke_reason?: string
}

/**
 * 消息状态响应
 */
export interface MessageStatusResponse {
  id: number
  is_read: boolean
  is_delivered: boolean
  is_revoked: boolean
  can_revoke: boolean
  status: string
  read_at?: string
  delivered_at?: string
  revoked_at?: string
}

/**
 * 内容检测结果
 */
export interface ContentCheckResult {
  is_sensitive: boolean
  sensitive_words: string[]
  score: number
  category: string
  filtered_content: string
  should_block: boolean
  reason?: string
}

// =================== 通知相关类型 ===================

/**
 * 通知类型枚举
 */
export type NotificationType = 'system' | 'new_post' | 'new_comment' | 'post_vote' | 'comment_vote' | 'welcome' | 'moderation'

/**
 * 创建通知请求
 */
export interface CreateNotificationRequest {
  title: string
  content: string
  type: string
  priority?: number
  metadata?: Record<string, any>
}

/**
 * 批量通知操作请求
 */
export interface BulkOperationRequest {
  notification_ids: number[]
}

/**
 * 广播通知请求
 */
export interface BroadcastNotificationRequest {
  title: string
  content: string
  type: string
  priority?: number
  metadata?: Record<string, any>
  user_ids?: number[]
}

/**
 * 通知设置请求
 */
export interface NotificationSettingsRequest {
  settings: Record<string, boolean>
}

/**
 * 通知响应
 */
export interface NotificationResponse {
  id: number
  title: string
  content: string
  type: NotificationType
  is_read: boolean
  created_at: string
  metadata?: Record<string, any>
  priority?: number
  related_post_id?: number
  related_comment_id?: number
  read_at?: string
  updated_at?: string
}

/**
 * 通知统计响应
 */
export interface NotificationStatsResponse {
  total_notifications: number
  unread_notifications: number
  notifications_by_type: Record<string, number>
}

/**
 * 未读通知数量响应
 */
export interface UnreadCountResponse {
  unread_count: number
}

/**
 * 通知设置响应
 */
export interface NotificationSettingsResponse {
  settings: Record<string, boolean>
}

/**
 * 通知查询参数
 */
export interface NotificationListParams {
  page?: number
  limit?: number  // 后端使用 limit 而不是 page_size
  type?: string
  unread_only?: boolean
}

/**
 * WebSocket通知消息
 */
export interface NotificationWebSocketMessage {
  type: 'notification'
  to: number
  content: string
  timestamp: number
  data: {
    notification_id: number
    type: NotificationType
    priority: number
    created_at: number
    [key: string]: any
  }
}
