# 🌿 Greendit - Modern Reddit-Style Full-Stack Social Community

<div align="center">

![Greendit Logo](https://img.shields.io/badge/Greendit-FullStack-4ade80?style=for-the-badge&logo=googlesheets&logoColor=white)

English | [中文](./README.md)

A production-grade full-stack forum system built with **Go 1.26 (DDD/Clean Architecture)** and **Vue 3.5 (Composition API)**.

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

[Backend Details](./greendit-server/README.md) | [Frontend Details](./greendit-web/README.en.md) | [Tutorials](./greendit-docs/Greendit项目学习教程.md)

</div>

## 📖 Overview

Greendit is a social community platform built with modern engineering best practices.
- **Backend**: Follows **DDD (Domain-Driven Design)** and **Clean Architecture** with Repository pattern, DTO decoupling, and architecture guardrail tests for high testability and extensibility.
- **Frontend**: Built with **Vue 3.5 + TypeScript 5.9**, featuring an eye-friendly **light green theme** using Tailwind CSS 4.1 OKLCH color space, with dark mode support and deep mobile interaction optimization.

---

## 🏗️ Full Tech Stack

### 🔧 Backend (Greendit-Server)
- **Language**: `Go 1.26` (generics & concurrency primitives)
- **Web Framework**: `Gin v1.11` (high-performance router)
- **ORM**: `GORM v1.31` (PostgreSQL 17 integration)
- **Architecture**: `DDD`, `Clean Architecture`, `Repository Pattern`, `Dependency Injection`, `Architecture Guardrails`
- **Data Layer**: `DTO decoupling`, `Transaction Manager`, `golang-migrate` (versioned migrations)
- **Middleware**: `JWT (dual token)`, `CORS`, `Zap (structured logging)`, `Viper (multi-env config)`, `Rate Limiting`
- **AI Integration**: `Anthropic SDK (Claude)`, `OpenAI SDK`, `Deepseek` — multi-provider AI Bot system
- **Communication & Async**:
  - `WebSocket (Gorilla)`: Real-time messaging, online presence, message revocation
  - `RabbitMQ`: 6 async workers (karma aggregation, community stats, notification delivery, bot replies, view counting, etc.)
- **Documentation**: `Swagger (swaggo/swag)` auto-generated (100% coverage)
- **Testing**: `Testify` unit tests, `k6` smoke/stress tests, architecture guardrail tests

### 🎨 Frontend (Greendit-Web)
- **Framework**: `Vue 3.5.28` (Composition API + `<script setup>`)
- **Build Tool**: `Vite 7.3` (blazing fast HMR & builds)
- **Type System**: `TypeScript 5.9.3` (strict type checking)
- **Styling**: `Tailwind CSS 4.1` (atomic CSS + OKLCH color space)
- **UI Components**: `Shadcn-vue` (based on Reka UI 2.8) + `Lucide Icons`
- **State Management**: `Pinia 3.0` (modular state, 5 stores)
- **Plugins**: `Vue Router 5.0`, `Axios 1.13`, `Marked 17` (Markdown), `Highlight.js` (code highlighting), `VueUse 14` (composable utilities)
- **Theme System**: Light green OKLCH theme + full dark mode support

### 🐳 Infrastructure
- **Database**: `PostgreSQL 17` (relational core)
- **Cache**: `Redis 7.0` (hot data acceleration & rate limiting)
- **Message Queue**: `RabbitMQ` (reliable delivery)
- **Object Storage**: `Tencent Cloud COS` (cloud-native media handling)
- **Containerization**: `Docker` & `Docker Compose` (one-click orchestration)
- **Reverse Proxy**: `Nginx` (static assets & SSL termination)

---

## 📁 Project Structure

```
greendit/                           # 🏠 Project Root
├── 📁 greendit-server/             # 🔧 Backend (DDD / Clean Architecture)
│   ├── cmd/                        # 🚀 Entry points (server, migrate, admin)
│   ├── internal/                   # 📦 Core business logic
│   │   ├── domain/                 # 🧠 Domain layer (Entities, Value Objects, Domain Services)
│   │   ├── app/                    # ⚙️ Application layer (12 use-case services)
│   │   ├── ports/                  # 📋 Ports (Repository/Provider abstractions)
│   │   ├── adapters/               # 🔌 Adapters (GORM, Redis, COS implementations)
│   │   ├── api/handlers/           # 🌐 Delivery layer (12 REST handler modules)
│   │   ├── middleware/             # 🛡️ Middleware (Auth, CORS, Rate Limit)
│   │   ├── workers/                # ⏱️ Async workers (6 background tasks)
│   │   ├── ai/                     # 🤖 AI integration (Claude, OpenAI, Deepseek)
│   │   ├── dto/                    # 📨 Data Transfer Objects
│   │   └── infra/                  # 🏗️ Infrastructure (DB, Cache, Queue, WS, Storage)
│   ├── migrations/                 # 🗄️ Versioned SQL migration scripts
│   ├── configs/                    # 🎭 Bot personality configs (SOUL.md)
│   ├── scripts/                    # 📜 Automation & k6 test scripts
│   └── docs/                       # 📖 Swagger API docs
├── 📁 greendit-web/                # 🌐 Frontend (Vue 3 + TS + Vite)
│   ├── src/
│   │   ├── api/                    # 📡 API layer (Axios + JWT auto-refresh)
│   │   ├── stores/                 # 🍍 Pinia stores (auth, post, community, notification, theme)
│   │   ├── composables/            # 🔧 Composables (~18)
│   │   ├── components/             # 🧩 Business components & Shadcn UI
│   │   ├── views/                  # 🖼️ Page views (20+ pages)
│   │   ├── types/                  # 🏷️ TypeScript type definitions
│   │   └── utils/                  # 🔨 Utility functions
├── 📁 greendit-mobile/             # 📱 Mobile App (planned)
├── 📁 greendit-docs/               # 📚 Full tutorial documentation
└── 📁 docker/                      # 🐳 Infrastructure orchestration
```

---

## 🌟 Core Features

- 🔐 **Security**: JWT dual-token mechanism, refresh token sliding renewal, rate limiting on sensitive operations.
- 💬 **Content**: Markdown-rendered mixed posts (text/image/link/poll), infinite nested comment trees, tag aggregation.
- 🏠 **Communities**: Reddit-style subreddit system, subscriptions, user karma scoring, follow system.
- 🤖 **AI Bot**: Multi-provider AI bots (Claude/OpenAI/Deepseek), @mention triggers, configurable personality.
- ⚡ **Real-time**: WebSocket messaging with read/unread status, 2-minute message revocation, online presence tracking.
- 🔔 **Notifications**: System broadcasts, upvote/reply interaction notifications, RabbitMQ async peak shaving.
- 🌙 **Theming**: Light green OKLCH eye-friendly theme + full dark mode support.
- 🛠️ **Engineering**: Architecture guardrail tests, `:id` RESTful conventions, 100% Swagger coverage, k6 stress testing.

---

## ⚡ Quick Start

### 1. Start Infrastructure
```bash
# Start Postgres 17, Redis, RabbitMQ
docker compose -f docker/pg_compose.yaml up -d
```

### 2. Run Backend
```bash
cd greendit-server
go run cmd/server/main.go
# Swagger: http://localhost:8080/swagger/index.html
```

### 3. Run Frontend
```bash
cd greendit-web
pnpm install
pnpm dev
# Browser: http://localhost:5173
```

---

## 🎯 Roadmap

- [x] **P0**: Core DDD architecture refactoring, DTO decoupling, Repository pattern
- [x] **P1**: API standardization (`:id` convention), 100% Swagger coverage, frontend type alignment
- [x] **P1.5**: AI Bot system, dark mode, real-time notifications, WebSocket messaging, k6 stress tests, architecture guardrails
- [ ] **P2 (In Progress)**: Redis cache consistency, global search (Elasticsearch)
- [ ] **P3**: Unit test coverage to 80%, E2E test integration
- [ ] **P4**: Mobile app (Flutter/React Native), i18n support

---

<div align="center">

**🌟 If Greendit helps you, please give it a Star on GitHub! 🌟**

Made with ❤️ by [MEKXH](https://github.com/MEKXH)

</div>
