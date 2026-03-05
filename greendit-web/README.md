# Greendit Web 前端

[English](./README.en.md) | [中文](./README.md)

<div align="center">

![Greendit Logo](https://img.shields.io/badge/Greendit-Forum-4ade80?style=for-the-badge&logo=vue.js&logoColor=white)

一个基于 Vue 3 + TypeScript 的现代化仿 Reddit 论坛前端应用

[![Vue.js](https://img.shields.io/badge/Vue.js-3.5.28-4FC08D?style=flat&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9.3-3178C6?style=flat&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-7.3.1-646CFF?style=flat&logo=vite&logoColor=white)](https://vitejs.dev/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4.1.18-38B2AC?style=flat&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![Pinia](https://img.shields.io/badge/Pinia-3.0.4-FFD859?style=flat&logo=vue.js&logoColor=white)](https://pinia.vuejs.org/)
[![Reka UI](https://img.shields.io/badge/Reka_UI-2.8.0-000000?style=flat&logo=vuedotjs&logoColor=white)](https://reka-ui.com/)
[![shadcn-vue](https://img.shields.io/badge/shadcn--vue-inspired-blue?style=flat&logo=vuedotjs&logoColor=white)](https://shadcn-vue.com/)

</div>

## 📖 项目简介

Greendit 是一个功能完整的仿 Reddit 论坛前端应用，采用淡绿色主题设计，提供现代化的用户体验。项目使用 Vue 3 Composition API、TypeScript 和 Tailwind CSS 构建，具有高度的可维护性和扩展性。

### 🌟 主要特色

- 🌿 **淡绿色主题** - 护眼的绿色配色系统
- 🌙 **深色主题支持** - 完整的深色模式适配
- 📱 **响应式设计** - 完美适配桌面和移动端
- 🎯 **用户体验** - 直观的界面和流畅的交互
- 🛠️ **现代技术栈** - Vue 3 + TypeScript + Vite
- 🧩 **组件化架构** - 高度可复用的组件设计
- 🔒 **完整认证** - 登录、注册、密码重置
- 💬 **社区功能** - 帖子发布、评论、投票系统
- 🔔 **通知系统** - 实时通知和消息管理
- 🔧 **性能优化** - 移动端检测和优化工具

## 🚀 快速开始

### 环境要求

- Node.js >= 18.0.0
- pnpm >= 10.0.0 (推荐)

### 安装和运行

```bash
# 克隆项目
git clone <repository-url>
cd greendit-web

# 安装依赖
pnpm install

# 启动开发服务器
pnpm dev

# 构建生产版本
pnpm build

# 预览生产构建
pnpm preview
```

应用将在 `http://localhost:5173` 启动。

### 环境变量配置

复制 `.env.example` 为 `.env`，并根据需要配置：

```bash
VITE_API_BASE_URL=http://localhost:8080/api/v1
VITE_API_PROXY_TARGET=http://localhost:8080
VITE_DEBUG_ENABLED=true
```

## 🏗️ 项目结构

```
src/
├── api/                 # API 层 (Axios + JWT 自动刷新)
│   ├── client.ts        # Axios 实例 (JWT 注入、401 自动刷新)
│   ├── auth.ts          # 认证 API
│   ├── post.ts          # 帖子 API
│   ├── comment.ts       # 评论 API
│   ├── community.ts     # 社区 API
│   ├── message.ts       # 消息 API
│   ├── notification.ts  # 通知 API
│   ├── upload.ts        # 上传 API
│   ├── tag.ts           # 标签 API
│   ├── bot.ts           # Bot API
│   └── admin.ts         # 管理员 API
├── stores/              # Pinia 状态管理 (5 个 Store)
│   ├── auth.ts          # 认证状态 (JWT Token 管理)
│   ├── post.ts          # 帖子缓存与乐观更新
│   ├── community.ts     # 社区数据
│   ├── notification.ts  # 通知状态
│   └── theme.ts         # 主题切换 (浅色/深色)
├── composables/         # 组合式函数 (~18 个)
│   ├── useMobile.ts     # 移动端检测
│   ├── useToast.ts      # Toast 通知
│   └── usePerformanceOptimization.ts
├── components/          # 可复用组件
│   ├── layout/          # 布局组件 (Header, Sidebar, Footer)
│   ├── ui/              # shadcn-vue UI 组件库
│   ├── PostCard.vue     # 帖子卡片
│   ├── CommentItem.vue  # 评论组件
│   ├── MarkdownRenderer.vue
│   └── ContentBlockRenderer.vue
├── views/               # 页面组件 (20+ 页面)
│   ├── auth/            # 认证页面 (Login, Register, ForgotPassword)
│   ├── Home.vue         # 首页 Feed
│   ├── Hot.vue / New.vue # 热门/最新
│   ├── Community.vue    # 社区详情
│   ├── Post.vue         # 帖子详情
│   ├── Messages.vue     # 实时私信
│   ├── Notifications.vue # 通知中心
│   ├── Settings.vue     # 用户设置
│   ├── admin/           # 管理后台
│   └── ...
├── router/              # Vue Router (懒加载 + 认证守卫)
├── types/               # TypeScript 类型定义
│   ├── api.ts           # 后端 DTO 类型
│   └── entities.ts      # 前端实体类型
├── layouts/             # 页面布局
├── lib/                 # 共享逻辑
└── utils/               # 工具函数
    ├── typeConverters.ts # DTO ↔ Entity 转换
    └── logger.ts        # 日志工具
```

## 🎯 功能特性

#### 👤 用户系统
- 登录 / 注册 / 忘记密码，JWT 双 Token 自动刷新
- 用户资料、Karma 积分、隐私设置、关注/粉丝

#### 🏛️ 社区功能
- 社区浏览、创建、订阅管理
- 帖子发布（文本/图片/链接/投票）、Markdown 渲染
- 无限嵌套评论树、投票系统、帖子收藏

#### 💬 实时通讯
- WebSocket 实时私信，消息已读/未读状态
- 2 分钟内消息撤回，在线状态追踪

#### 🔔 通知系统
- 系统广播、点赞、回复、关注等互动通知
- 批量已读/删除，通知偏好设置

#### 🌙 主题与体验
- 淡绿色 OKLCH 护眼主题 + 完整深色模式
- 响应式设计，移动端深度优化
- 代码分割与懒加载，性能优化

## 🎨 设计系统

### 主题色彩

#### 浅色主题

- **主色调**: `oklch(0.55 0.18 142.3)` - 清新的绿色
- **背景色**: `oklch(0.98 0.01 142.3)` - 淡绿色背景
- **强调色**: `oklch(0.92 0.03 142.3)` - 浅绿色强调

#### 深色主题

- **背景适配** - 暗色模式下的绿色一致性
- **对比度优化** - 确保可访问性

### 组件设计

- 圆角和阴影效果
- 流畅动画和交互反馈
- 响应式布局

## 🛠️ 开发指南

### 技术栈

| 技术         | 版本    | 用途                              |
| ------------ | ------- | --------------------------------- |
| Vue.js       | 3.5.28  | 响应式前端框架                    |
| TypeScript   | 5.9.3   | 类型安全的 JavaScript             |
| Vite         | 7.3.1   | 快速构建工具                      |
| Vue Router   | 5.0.2   | 单页应用路由                      |
| Pinia        | 3.0.4   | 现代状态管理                      |
| Tailwind CSS | 4.1.18  | 原子化 CSS 框架 (OKLCH 色彩空间)  |
| Reka UI      | 2.8.0   | 高质量 UI 组件库 (shadcn-vue 风格)|
| Lucide Vue   | 0.564.0 | 现代图标库                        |
| Axios        | 1.13.5  | HTTP 客户端                       |
| Marked       | 17.0.2  | Markdown 解析器                   |
| Highlight.js | 11.11.1 | 代码语法高亮                      |
| VueUse       | 14.2.1  | Vue 组合式工具集                  |

### 开发约定

- 使用 Composition API 和 `<script setup>`
- 组件名 PascalCase，Props/Emits 类型化
- 优先 Tailwind 类名，自定义样式 scoped
- Pinia 按模块划分 store

### 代码示例

#### 新组件

```vue
<template>
  <div class="max-w-4xl mx-auto">
    <h1 class="text-2xl font-bold text-gray-900 mb-6">页面标题</h1>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";

const isLoading = ref(false);

onMounted(() => {
  // 初始化
});
</script>
```

## 🌐 部署

### 构建与部署

```bash
pnpm build
```

支持 Vercel、Netlify、GitHub Pages 等平台。配置生产环境变量如 `VITE_API_BASE_URL`。

## 📈 后续计划

- [ ] 全局搜索与内容推荐
- [ ] 多语言支持 (i18n)
- [ ] PWA 应用
- [ ] 移动端 App (Flutter/React Native)

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支: `git checkout -b feature/YourFeature`
3. 提交: `git commit -m 'feat: Add YourFeature'`
4. 推送并 Pull Request

使用 Conventional Commits 规范。

## 📝 许可证

MIT 许可证 - 查看 [LICENSE](LICENSE)。

## 🙏 致谢

感谢开源社区贡献：

- [Vue.js](https://vuejs.org/)
- [Tailwind CSS](https://tailwindcss.com/)
- [shadcn-vue](https://shadcn-vue.com/)
- [Vite](https://vitejs.dev/)
- [Pinia](https://pinia.vuejs.org/)

---

<div align="center">

Made with ❤️ and Vue.js

</div>
