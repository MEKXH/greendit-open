# 🌿 Greendit - 现代化 Reddit 风格全栈社交社区

<div align="center">

![Greendit Logo](https://img.shields.io/badge/Greendit-FullStack-4ade80?style=for-the-badge&logo=googlesheets&logoColor=white)

[English](./README.en.md) | 中文

一个基于 **Go 1.26 (DDD/Clean Architecture)** 和 **Vue 3.5 (Composition API)** 构建的生产级全栈论坛系统。

[![Go Version](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![Vue Version](https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat&logo=vue.js&logoColor=white)](https://vuejs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?style=flat&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-7.3-646CFF?style=flat&logo=vite&logoColor=white)](https://vitejs.dev/)
[![Architecture](https://img.shields.io/badge/Architecture-DDD%2FClean-orange?style=flat)](https://en.wikipedia.org/wiki/Domain-driven_design)
[![Tailwind](https://img.shields.io/badge/Tailwind-4.1-38B2AC?style=flat&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-4169E1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7.0-DC382D?style=flat&logo=redis&logoColor=white)](https://redis.io/)
[![RabbitMQ](https://img.shields.io/badge/RabbitMQ-3.12-FF6600?style=flat&logo=rabbitmq&logoColor=white)](https://www.rabbitmq.com/)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://github.com/MEKXH/greendit/pulls)

[后端详情](./greendit-server/README-zh.md) | [前端详情](./greendit-web/README.md) | [学习教程](./greendit-docs/Greendit项目学习教程.md)

</div>

## 📖 项目简介

Greendit 是一个遵循现代工程最佳实践构建的社交社区平台。
- **后端**: 采用 **DDD (领域驱动设计)** 与 **Clean Architecture (整洁架构)**，通过 Repository 模式、DTO 解耦和架构守卫测试实现极高的可测试性与扩展性。
- **前端**: 采用 **Vue 3.5 + TypeScript 5.9** 构建，利用 **Tailwind CSS 4.1** 的 OKLCH 色彩空间打造极致护眼的 **淡绿色主题**，支持深色模式，并针对移动端进行了深度交互优化。

---

## 🏗️ 全技术栈矩阵

### 🔧 后端核心 (Greendit-Server)
- **语言引擎**: `Go 1.26` (利用泛型与并发原语)
- **Web 框架**: `Gin v1.11` (高性能路由引擎)
- **ORM 映射**: `GORM v1.31` (集成 PostgreSQL 17 特性)
- **架构范式**: `DDD`, `Clean Architecture`, `Repository Pattern`, `Dependency Injection`, `Architecture Guardrails`
- **数据治理**: `DTO 解耦层`, `Transaction Manager` (跨仓储事务), `golang-migrate` (版本化迁移)
- **中间件**: `JWT (双 Token)`, `CORS`, `Zap (结构化日志)`, `Viper (多环境配置)`, `Rate Limiting`
- **AI 集成**: `Anthropic SDK (Claude)`, `OpenAI SDK`, `Deepseek` — 多供应商 AI Bot 系统
- **通信与异步**:
  - `WebSocket (Gorilla)`: 实时私信、在线状态感知、消息撤回
  - `RabbitMQ`: 6 个异步 Worker（Karma 聚合、社区统计、通知投递、Bot 回复、浏览计数等）
- **文档方案**: `Swagger (swaggo/swag)` 自动生成 (100% 覆盖)
- **测试体系**: `Testify` 单元测试, `k6` 冒烟/压力测试, 架构守卫测试

### 🎨 前端生态 (Greendit-Web)
- **核心框架**: `Vue 3.5.28` (Composition API + `<script setup>`)
- **构建工具**: `Vite 7.3` (极速热更新与构建)
- **类型系统**: `TypeScript 5.9.3` (严格类型检查)
- **样式引擎**: `Tailwind CSS 4.1` (原子化 CSS + OKLCH 色彩空间)
- **UI 组件库**: `Shadcn-vue` (基于 Reka UI 2.8) + `Lucide Icons`
- **状态管理**: `Pinia 3.0` (模块化状态，5 个 Store)
- **功能插件**: `Vue Router 5.0`, `Axios 1.13`, `Marked 17` (Markdown 渲染), `Highlight.js` (代码高亮), `VueUse 14` (组合式工具集)
- **主题系统**: 淡绿色 OKLCH 主题 + 完整深色模式支持

### 🐳 基础设施与运维
- **数据库**: `PostgreSQL 17` (关系型核心)
- **缓存层**: `Redis 7.0` (热点加速与速率限制)
- **消息队列**: `RabbitMQ` (可靠性投递)
- **对象存储**: `Tencent Cloud COS` (云原生媒体处理)
- **容器化**: `Docker` & `Docker Compose` (一键全栈编排)
- **反向代理**: `Nginx` (静态资源与 SSL 卸载)

---

## 📁 项目结构

```
greendit/                           # 🏠 项目根目录
├── 📁 greendit-server/             # 🔧 后端服务 (DDD / Clean Architecture)
│   ├── cmd/                        # 🚀 启动入口 (server, migrate, admin)
│   ├── internal/                   # 📦 核心业务逻辑
│   │   ├── domain/                 # 🧠 领域层 (Entities, Value Objects, Domain Services)
│   │   ├── app/                    # ⚙️ 应用层 (12 个用例服务)
│   │   ├── ports/                  # 📋 端口层 (Repository/Provider 抽象)
│   │   ├── adapters/               # 🔌 适配器层 (GORM, Redis, COS 实现)
│   │   ├── api/handlers/           # 🌐 接口层 (12 个 REST Handler 模块)
│   │   ├── middleware/             # 🛡️ 中间件 (Auth, CORS, Rate Limit)
│   │   ├── workers/                # ⏱️ 异步 Worker (6 个后台任务)
│   │   ├── ai/                     # 🤖 AI 集成 (Claude, OpenAI, Deepseek)
│   │   ├── dto/                    # 📨 数据传输对象
│   │   └── infra/                  # 🏗️ 基础设施 (DB, Cache, Queue, WS, Storage)
│   ├── migrations/                 # 🗄️ SQL 版本化迁移脚本
│   ├── configs/                    # 🎭 Bot 人格配置 (SOUL.md)
│   ├── scripts/                    # 📜 自动化与 k6 测试脚本
│   └── docs/                       # 📖 Swagger API 文档
├── 📁 greendit-web/                # 🌐 前端项目 (Vue 3 + TS + Vite)
│   ├── src/
│   │   ├── api/                    # 📡 API 层 (Axios + JWT 自动刷新)
│   │   ├── stores/                 # 🍍 Pinia 状态 (auth, post, community, notification, theme)
│   │   ├── composables/            # 🔧 组合式函数 (~18 个)
│   │   ├── components/             # 🧩 业务组件与 Shadcn UI
│   │   ├── views/                  # 🖼️ 页面视图 (20+ 页面)
│   │   ├── types/                  # 🏷️ TypeScript 类型定义
│   │   └── utils/                  # 🔨 工具函数
├── 📁 greendit-mobile/             # 📱 移动端 App (规划中)
├── 📁 greendit-docs/               # 📚 项目全套教程文档
└── 📁 docker/                      # 🐳 基础设施环境编排
```

---

## 🌟 核心功能特性

- 🔐 **安全体系**: JWT 双 Token 机制，Refresh Token 滑动续期，敏感操作限流保护。
- 💬 **内容生态**: Markdown 渲染混合帖子（文本/图片/链接/投票），无限嵌套评论树，标签聚合。
- 🏠 **社区互动**: Reddit 风格 Subreddit 机制，社区订阅，用户 Karma 积分，关注系统。
- 🤖 **AI Bot**: 多供应商 AI Bot（Claude/OpenAI/Deepseek），@提及触发，可配置人格。
- ⚡ **实时体验**: WebSocket 私信已读/未读状态感知，2 分钟内消息撤回，在线状态追踪。
- 🔔 **通知矩阵**: 系统广播、点赞、回复等互动通知，RabbitMQ 异步削峰填谷。
- 🌙 **主题切换**: 淡绿色 OKLCH 护眼主题 + 完整深色模式适配。
- 🛠️ **工程规范**: 架构守卫测试，`:id` RESTful 规范，Swagger 100% 覆盖，k6 压测。

---

## ⚡ 快速开始

### 1. 启动基础设施
```bash
# 启动 Postgres 17, Redis, RabbitMQ
docker compose -f docker/pg_compose.yaml up -d
```

### 2. 运行后端
```bash
cd greendit-server
go run cmd/server/main.go
# Swagger 地址: http://localhost:8080/swagger/index.html
```

### 3. 运行前端
```bash
cd greendit-web
pnpm install
pnpm dev
# 浏览器访问: http://localhost:5173
```

---

## 🎯 项目路线图 (Roadmap)

- [x] **P0**: 核心架构 DDD 重构、DTO 解耦、Repository 转型
- [x] **P1**: API 标准化（`:id` 规范）、Swagger 100% 覆盖、前端类型对齐
- [x] **P1.5**: AI Bot 系统、深色模式、实时通知、WebSocket 私信、k6 压测、架构守卫
- [ ] **P2 (In Progress)**: Redis 缓存一致性治理、全局搜索 (Elasticsearch)
- [ ] **P3**: 单元测试覆盖率提升至 80%、E2E 测试集成
- [ ] **P4**: 移动端 App (Flutter/React Native)、多语言支持 (i18n)

---

<div align="center">

**🌟 如果 Greendit 对你有帮助，请在 GitHub 给它一个 Star！🌟**

Made with ❤️ by [MEKXH](https://github.com/MEKXH)

</div>