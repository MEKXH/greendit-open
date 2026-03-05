# Greendit - 类 Reddit 论坛后端服务

> **Language / 语言选择**: [English](README.md) | [中文](README-zh.md)

基于 Go、Gin 和 GORM 构建的高性能、企业级类 Reddit 论坛 RESTful API 后端。本项目遵循**整洁架构 (Clean Architecture)** 与**领域驱动设计 (DDD)** 原则，确保代码的高度可维护性与可测试性。

## 功能特性

- **整洁架构**: 严格的分层设计（领域层、应用层、基础设施层、API 层），配合架构守卫测试。
- **DDD 导向**: 丰富的领域实体、值对象与清晰的聚合根边界。
- **身份认证**: 基于 JWT 的认证体系，支持双令牌（Access/Refresh）轮换与黑名单机制。
- **社区管理**: 创建、管理并订阅子论坛，支持精细化的隐私与通知设置。
- **内容发布**: 多类型帖子（文本、图片、链接），支持可排序内容块与摘要自动生成。
- **深度互动**: 嵌套式评论树、点赞/点踩投票、帖子收藏、用户关注系统。
- **用户画像**: 详尽的个人资料、信誉分（Karma）系统、隐私可见性控制。
- **AI Bot 系统**: 多供应商 AI Bot（Claude、OpenAI、Deepseek），支持 @提及触发与个性化配置。
- **实时通讯**: 基于 WebSocket 的实时私信，支持 HTTP 降级兼容与消息撤回。
- **通知系统**: 多通道（实时推送/持久化）通知，支持优先级管理、批量操作与系统广播。
- **异步 Worker**: 后台工作线程处理 Karma 聚合、社区统计同步、通知投递、Bot 回复、帖子浏览计数等。
- **智能存储**: 具备内容类型自动识别与校验的文件上传系统（集成腾讯云 COS）。
- **可观测性**: 结构化日志（Zap）、健康检查接口（`/health`、`/livez`、`/readyz`）、Swagger 文档。
- **高可用保障**: Redis 缓存、RabbitMQ 异步处理、基于 golang-migrate 的数据库版本迁移。

## 项目结构

```
greendit-server/
├── cmd/
│   ├── server/                # 应用程序启动入口
│   ├── migrate/               # 数据库迁移 CLI 工具（golang-migrate）
│   ├── admin/                 # 管理员权限管理 CLI
│   └── k6report/              # k6 测试报告生成器
├── internal/
│   ├── domain/                # [核心] 领域实体、值对象、领域服务
│   │   ├── comment/           #   评论实体与输入类型
│   │   ├── common/            #   共享类型（分页）
│   │   ├── community/         #   社区实体、类型、领域服务
│   │   ├── message/           #   消息实体与类型
│   │   ├── notification/      #   通知实体与类型
│   │   ├── post/              #   帖子实体、输入、内容块类型
│   │   ├── tag/               #   标签实体与类型
│   │   ├── upload/            #   上传实体与文件类型校验
│   │   ├── user/              #   用户实体、资料、角色、类型
│   │   └── vote/              #   投票实体与类型
│   ├── app/                   # [用例] 应用服务层
│   │   ├── auth/              #   认证服务（注册、登录、JWT）
│   │   ├── bot/               #   AI Bot 服务（多供应商）
│   │   ├── chat/              #   聊天服务
│   │   ├── comment/           #   评论 CRUD 与评论树操作
│   │   ├── community/         #   社区管理与订阅
│   │   ├── message/           #   消息服务与 Bot 回复支持
│   │   ├── notification/      #   通知投递与广播
│   │   ├── post/              #   帖子 CRUD 与缓存
│   │   ├── tag/               #   标签管理
│   │   ├── upload/            #   文件上传编排
│   │   ├── user/              #   用户管理与关注系统
│   │   └── vote/              #   投票逻辑与评分计算
│   ├── ports/                 # [接口] 仓储与提供者抽象
│   ├── adapters/              # [实现] GORM 仓储、Redis、COS
│   │   └── repository/        #   具体仓储实现
│   ├── api/                   # [交付] Gin 处理器与模块化路由
│   │   └── handlers/          #   HTTP 请求处理器（12 个模块）
│   ├── middleware/            # 认证、CORS、限流、安全头中间件
│   ├── ai/                    # 多供应商 AI 集成（Claude、OpenAI、Deepseek）
│   ├── workers/               # 异步后台 Worker（6 个）
│   ├── services/              # 服务管理器（依赖注入容器）
│   ├── migration/             # golang-migrate 封装
│   ├── guardrails/            # 架构守卫测试
│   ├── asyncx/                # 异步任务工具
│   ├── errx/                  # 统一业务错误模型
│   ├── dto/                   # API 契约数据传输对象
│   ├── infra/                 # [基础设施] 横切关注点
│   │   ├── auth/              #   令牌生成/验证
│   │   ├── cache/             #   Redis 缓存服务
│   │   ├── config/            #   Viper 配置加载
│   │   ├── database/          #   PostgreSQL 连接管理
│   │   ├── logger/            #   Zap 结构化日志
│   │   ├── queue/             #   RabbitMQ 消息队列
│   │   ├── storage/           #   云存储集成
│   │   └── websocket/         #   WebSocket 连接管理器
│   ├── models/                # GORM 数据模型
│   └── testutils/             # 测试工具
├── migrations/                # 版本化 SQL 迁移脚本
├── configs/                   # Bot 人格配置文件（SOUL.md、characters/）
├── scripts/                   # 自动化脚本与 k6 测试脚本
└── docs/                      # API 规范与架构文档
```

## 快速开始

### 一键启动（推荐）

**Windows**:
```powershell
./scripts/start.ps1
```

**Unix/Linux/macOS**:
```bash
./scripts/start.sh
```

**使用 Makefile**:
```bash
make dev
```

### 环境要求

- **Go**: 1.26+
- **k6**: 最新稳定版（用于冒烟/压测）
- **数据库**: PostgreSQL 17+
- **缓存**: Redis 8+（推荐）
- **消息队列**: RabbitMQ 3+（异步 Worker 必需）
- **云存储**: 腾讯云 COS（可选）

### 安装步骤

1. **克隆并初始化**
```bash
git clone <repository-url>
cd greendit/greendit-server
go mod download
cp .env.example .env
```

2. **数据库迁移**
```bash
go run ./cmd/migrate up
```

3. **运行服务**
```bash
go run ./cmd/server/main.go
# 或使用 Air 热重载
air
```

## 数据库迁移

本项目使用 [golang-migrate](https://github.com/golang-migrate/migrate) 进行版本化 SQL 迁移。所有迁移文件位于 `migrations/` 目录。

### CLI 命令参考

```bash
# 执行所有未应用的迁移
go run ./cmd/migrate up

# 回滚所有迁移（交互式确认）
go run ./cmd/migrate down

# 向上迁移 N 步（N 为负数则回滚）
go run ./cmd/migrate step 1
go run ./cmd/migrate step -- -1

# 查看当前迁移版本与状态
go run ./cmd/migrate version

# 强制设置版本号（修复脏状态）
go run ./cmd/migrate force 5

# 创建新迁移文件对（up.sql + down.sql）
go run ./cmd/migrate create add_user_avatar
```

## 管理员 CLI

通过命令行授予或撤销管理员权限：

```bash
# 授予管理员权限
go run ./cmd/admin -username yourname -grant -confirm

# 撤销管理员权限
go run ./cmd/admin -user-id 123 -revoke -confirm
```

## 测试指南

### 单元测试
```bash
go test ./... -cover
```

### 覆盖率验证

跟踪全仓覆盖率趋势：
```bash
go test ./... -coverprofile=coverage-all
go tool cover -func=coverage-all | rg "^total:"
```

执行核心业务层覆盖率门禁（`internal/app` + `internal/domain`，排除 `internal/app/bot`）：
```bash
# Bash
core_pkgs=$(go list ./internal/app/... ./internal/domain/... | grep -v '/internal/app/bot$')
go test $core_pkgs -coverprofile=coverage-core
go tool cover -func=coverage-core | rg "^total:"

# PowerShell
$corePkgs = (go list ./internal/app/... ./internal/domain/... | rg -v '/internal/app/bot$')
go test $corePkgs -coverprofile=coverage-core
go tool cover -func=coverage-core | rg "^total:"
```

### 架构守卫测试
```bash
# 验证整洁架构分层约束
make verify-guardrails
```

### 质量验证
```bash
# 最小质量门禁（守卫 + 关键包）
make verify-min

# 全量测试套件
make verify-full
```

### API 冒烟测试（k6）
```bash
make smoke

# 加入鉴权校验
SMOKE_USERNAME=admin SMOKE_PASSWORD=password123 make smoke
```

### API 压力测试（k6）
```bash
# 默认压测配置
make stress

# 自定义并发与持续时间
TARGET_VUS=300 RAMP_UP=1m STEADY=3m RAMP_DOWN=30s make stress
```

### 全 API 压力测试（k6）
```bash
# 所有路由分组，自动创建测试用户
make stress-all

# 使用固定用户账号
ALL_API_USER1=admin ALL_API_PASS1=password123 ALL_API_USER2=tester ALL_API_PASS2=Password123! make stress-all
```

## API 接口概览

所有接口统一使用 `/api/v1` 前缀，返回标准化 JSON 响应。

- **认证**: `/api/v1/auth/*` — 注册、登录、令牌刷新、个人资料
- **用户**: `/api/v1/users/*` — 资料修改、隐私设置、收藏夹、关注/取关、粉丝列表、关注列表
- **社区**: `/api/v1/communities/*` — CRUD、帖子列表、订阅管理、统计
- **帖子**: `/api/v1/posts/*` — CRUD、标签关联、投票、评论管理
- **评论**: `/api/v1/comments/*` — 内容更新、删除、投票
- **私信**: `/api/v1/messages/*` — 实时发送、会话列表、消息搜索、撤回
- **通知**: `/api/v1/notifications/*` — 通知列表、设置、批量操作、系统广播
- **Bot**: `/api/v1/bots/*` — Bot 列表、Bot 统计（管理员）
- **标签**: `/api/v1/tags/*` — 热门标签、标签搜索、管理
- **上传**: `/api/v1/upload/*` — 图片/文件上传、多类型安全校验

### 系统接口

- `GET /health` — 完整健康检查（DB、Redis、RabbitMQ）
- `GET /livez` — 存活探针
- `GET /readyz` — 就绪探针
- `GET /swagger/index.html` — Swagger API 文档

## 异步 Worker

服务器通过 RabbitMQ 运行后台 Worker，处理非阻塞操作：

| Worker | 职责 |
|--------|------|
| `karma_worker` | 聚合并更新用户 Karma 分数 |
| `community_worker` | 同步社区成员/帖子统计数据 |
| `notification_worker` | 向用户投递通知 |
| `notification_event_worker` | 处理通知触发事件 |
| `bot_worker` | 处理 AI Bot 回复请求 |
| `post_worker` | 处理异步帖子操作（浏览计数） |

## 技术栈

| 分类 | 技术 |
|------|------|
| **语言** | Go 1.26 |
| **Web 框架** | [Gin](https://gin-gonic.com/) v1.11 |
| **ORM** | [GORM](https://gorm.io/) v1.31 |
| **数据库** | PostgreSQL 17+ |
| **缓存** | [go-redis](https://github.com/redis/go-redis) v9.18 |
| **消息队列** | [RabbitMQ](https://www.rabbitmq.com/) (amqp091-go) |
| **认证** | [golang-jwt](https://github.com/golang-jwt/jwt) v5.3 |
| **WebSocket** | [Gorilla WebSocket](https://github.com/gorilla/websocket) v1.5 |
| **AI (Claude)** | [Anthropic SDK](https://github.com/anthropics/anthropic-sdk-go) v1.26 |
| **AI (OpenAI/Deepseek)** | [OpenAI Go SDK](https://github.com/openai/openai-go) v3.22 |
| **数据库迁移** | [golang-migrate](https://github.com/golang-migrate/migrate) v4.19 |
| **日志** | [Zap](https://github.com/uber-go/zap) v1.27 |
| **配置** | [Viper](https://github.com/spf13/viper) v1.21 |
| **文档** | [Swagger/Swag](https://github.com/swaggo/swag) v1.16 |
| **测试** | [Testify](https://github.com/stretchr/testify) v1.11, k6 |
| **文件存储** | [腾讯云 COS SDK](https://github.com/tencentyun/cos-go-sdk-v5) v0.7 |

## Docker 部署

请参阅 [README-docker.md](README-docker.md) 获取完整的 Docker Compose 部署指南，包括：
- 一键多服务启动
- 千万级用户性能调优
- 生产环境安全清单
- 备份与恢复方案

## 许可证

本项目采用 MIT 许可证。详情请参阅 [LICENSE](../LICENSE) 文件。
