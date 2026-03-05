# Greendit - Reddit-like Forum Backend

> **Language / 语言选择**: [English](README.md) | [中文](README-zh.md)

A robust, enterprise-grade RESTful API backend for a Reddit-like forum built with Go, Gin, and GORM. This project follows **Clean Architecture** and **DDD (Domain-Driven Design)** principles to ensure high maintainability and testability.

## Features

- **Clean Architecture**: Strict layer separation (Domain, Application, Infrastructure, API) with architecture guardrail tests.
- **DDD Oriented**: Rich domain entities, value objects, and clear aggregate boundaries.
- **Authentication**: JWT-based auth with access/refresh token rotation and token blacklisting.
- **Communities**: Create, manage, and subscribe to subreddits with granular privacy and notification settings.
- **Content**: Multi-type posts (text, image, link) with orderable content blocks and automatic summaries.
- **Interactions**: Nested comment trees, voting (upvote/downvote), post saving, and user follow system.
- **Profiles**: Comprehensive user profiles, karma system, and privacy controls.
- **AI Bot System**: Multi-provider AI bot (Claude, OpenAI, Deepseek) with @mention triggers and configurable personality.
- **Real-time Messaging**: Private messaging via WebSocket with HTTP fallback and message revocation.
- **Notifications**: Multi-channel (real-time/DB) notifications with priority, bulk actions, and broadcast.
- **Async Workers**: Background workers for karma aggregation, community stats sync, notification delivery, bot replies, and post view counting.
- **File Storage**: Smart file upload with content-type verification (Tencent Cloud COS).
- **Observability**: Structured logging (Zap), health checks (`/health`, `/livez`, `/readyz`), and Swagger documentation.
- **Infrastructure**: Redis caching, RabbitMQ async processing, and database migrations via golang-migrate.

## Project Structure

```
greendit-server/
├── cmd/
│   ├── server/                # Application entry point
│   ├── migrate/               # Database migration CLI (golang-migrate)
│   ├── admin/                 # Admin privilege management CLI
│   └── k6report/              # k6 test report generator
├── internal/
│   ├── domain/                # [Core] Entities, Value Objects, Domain Services
│   │   ├── comment/           #   Comment entity and input types
│   │   ├── common/            #   Shared types (pagination)
│   │   ├── community/         #   Community entity, types, domain service
│   │   ├── message/           #   Message entity and types
│   │   ├── notification/      #   Notification entity and types
│   │   ├── post/              #   Post entity, input, content block types
│   │   ├── tag/               #   Tag entity and types
│   │   ├── upload/            #   Upload entity and file type validation
│   │   ├── user/              #   User entity, profile, roles, types
│   │   └── vote/              #   Vote entity and types
│   ├── app/                   # [Use Cases] Application Services
│   │   ├── auth/              #   Authentication (register, login, JWT)
│   │   ├── bot/               #   AI Bot service (multi-provider)
│   │   ├── chat/              #   Chat service
│   │   ├── comment/           #   Comment CRUD and tree operations
│   │   ├── community/         #   Community management and subscriptions
│   │   ├── message/           #   Messaging with bot reply support
│   │   ├── notification/      #   Notification delivery and broadcast
│   │   ├── post/              #   Post CRUD with caching
│   │   ├── tag/               #   Tag management
│   │   ├── upload/            #   File upload orchestration
│   │   ├── user/              #   User management and follow system
│   │   └── vote/              #   Voting logic and score calculation
│   ├── ports/                 # [Interfaces] Repository and provider abstractions
│   ├── adapters/              # [Implementation] GORM repos, Redis, COS
│   │   └── repository/        #   Concrete repository implementations
│   ├── api/                   # [Delivery] Gin handlers and modular routing
│   │   └── handlers/          #   HTTP request handlers (12 modules)
│   ├── middleware/            # Auth, CORS, rate limiting, security headers
│   ├── ai/                    # Multi-provider AI integration (Claude, OpenAI, Deepseek)
│   ├── workers/               # Async background workers (6 workers)
│   ├── services/              # Service manager (DI container)
│   ├── migration/             # golang-migrate wrapper
│   ├── guardrails/            # Architecture guardrail tests
│   ├── asyncx/                # Async task utilities
│   ├── errx/                  # Unified business error model
│   ├── dto/                   # Data Transfer Objects for API contracts
│   ├── infra/                 # [Infrastructure] Cross-cutting concerns
│   │   ├── auth/              #   Token generation/validation
│   │   ├── cache/             #   Redis cache service
│   │   ├── config/            #   Viper configuration loading
│   │   ├── database/          #   PostgreSQL connection management
│   │   ├── logger/            #   Zap structured logging
│   │   ├── queue/             #   RabbitMQ message queue
│   │   ├── storage/           #   Cloud storage integration
│   │   └── websocket/         #   WebSocket connection manager
│   ├── models/                # GORM data models
│   └── testutils/             # Test utilities
├── migrations/                # SQL versioned migration scripts
├── configs/                   # Bot personality files (SOUL.md, characters/)
├── scripts/                   # Automation scripts and k6 test suites
└── docs/                      # API specs and architecture documentation
```

## Quick Start

### One-Click Start (Recommended)

**Windows**:
```powershell
./scripts/start.ps1
```

**Unix/Linux/macOS**:
```bash
./scripts/start.sh
```

**Using Makefile**:
```bash
make dev
```

### Prerequisites

- **Go**: 1.26+
- **k6**: Latest stable (for smoke/load testing)
- **Database**: PostgreSQL 17+
- **Cache**: Redis 8+ (recommended)
- **Message Queue**: RabbitMQ 3+ (required for async workers)
- **Cloud Storage**: Tencent Cloud COS (optional)

### Installation

1. **Clone & Setup**
```bash
git clone <repository-url>
cd greendit/greendit-server
go mod download
cp .env.example .env
```

2. **Database Migration**
```bash
go run ./cmd/migrate up
```

3. **Run Server**
```bash
go run ./cmd/server/main.go
# Or with hot reload
air
```

## Database Migration

The project uses [golang-migrate](https://github.com/golang-migrate/migrate) for versioned SQL migrations. All migration files live in the `migrations/` directory.

### CLI Reference

```bash
# Apply all pending migrations
go run ./cmd/migrate up

# Rollback all migrations (interactive confirmation)
go run ./cmd/migrate down

# Migrate N steps forward (or backward with negative N)
go run ./cmd/migrate step 1
go run ./cmd/migrate step -- -1

# Check current migration version and status
go run ./cmd/migrate version

# Force-set version (fix dirty state)
go run ./cmd/migrate force 5

# Create a new migration file pair (up.sql + down.sql)
go run ./cmd/migrate create add_user_avatar
```

## Admin CLI

Grant or revoke admin privileges from the command line:

```bash
# Grant admin
go run ./cmd/admin -username yourname -grant -confirm

# Revoke admin
go run ./cmd/admin -user-id 123 -revoke -confirm
```

## Testing

### Unit Tests
```bash
go test ./... -cover
```

### Coverage Verification

Track full-repo trend coverage:
```bash
go test ./... -coverprofile=coverage-all
go tool cover -func=coverage-all | rg "^total:"
```

Enforce core business-layer coverage gate (`internal/app` + `internal/domain`, excluding `internal/app/bot`):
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

### Architecture Guardrails
```bash
# Verify Clean Architecture layer constraints
make verify-guardrails
```

### Quality Verification
```bash
# Minimum quality gate (guardrails + critical packages)
make verify-min

# Full test suite
make verify-full
```

### API Smoke Test (k6)
```bash
make smoke

# With auth checks
SMOKE_USERNAME=admin SMOKE_PASSWORD=password123 make smoke
```

### API Stress Test (k6)
```bash
# Default staged load profile
make stress

# Custom VUs and duration
TARGET_VUS=300 RAMP_UP=1m STEADY=3m RAMP_DOWN=30s make stress
```

### Full API Stress Test (k6)
```bash
# All route groups with auto-created test users
make stress-all

# With fixed users
ALL_API_USER1=admin ALL_API_PASS1=password123 ALL_API_USER2=tester ALL_API_PASS2=Password123! make stress-all
```

## API Endpoints Summary

All endpoints are versioned under `/api/v1` and return standardized JSON responses.

- **Auth**: `/api/v1/auth/*` — Register, Login, Refresh, Profile
- **User**: `/api/v1/users/*` — Profile, Privacy, Saved Posts, Follow/Unfollow, Followers, Following
- **Community**: `/api/v1/communities/*` — CRUD, Posts, Subscription, Stats
- **Post**: `/api/v1/posts/*` — CRUD, Tags, Vote, Comments
- **Comment**: `/api/v1/comments/*` — Update, Delete, Vote
- **Message**: `/api/v1/messages/*` — Real-time Send, Conversations, Search, Revoke
- **Notification**: `/api/v1/notifications/*` — List, Settings, Bulk Ops, Broadcast
- **Bot**: `/api/v1/bots/*` — List Bots, Bot Stats (admin)
- **Tag**: `/api/v1/tags/*` — Popular, Search, Management
- **Upload**: `/api/v1/upload/*` — Image, File, Multi-type validation

### System Endpoints

- `GET /health` — Full health check (DB, Redis, RabbitMQ)
- `GET /livez` — Liveness probe
- `GET /readyz` — Readiness probe
- `GET /swagger/index.html` — Swagger API documentation

## Async Workers

The server runs background workers (via RabbitMQ) for non-blocking operations:

| Worker | Responsibility |
|--------|---------------|
| `karma_worker` | Aggregate and update user karma scores |
| `community_worker` | Sync community member/post statistics |
| `notification_worker` | Deliver notifications to users |
| `notification_event_worker` | Process notification trigger events |
| `bot_worker` | Process AI bot reply requests |
| `post_worker` | Handle async post operations (view counts) |

## Tech Stack

| Category | Technology |
|----------|-----------|
| **Language** | Go 1.26 |
| **Web Framework** | [Gin](https://gin-gonic.com/) v1.11 |
| **ORM** | [GORM](https://gorm.io/) v1.31 |
| **Database** | PostgreSQL 17+ |
| **Cache** | [go-redis](https://github.com/redis/go-redis) v9.18 |
| **Message Queue** | [RabbitMQ](https://www.rabbitmq.com/) (amqp091-go) |
| **Auth** | [golang-jwt](https://github.com/golang-jwt/jwt) v5.3 |
| **WebSocket** | [Gorilla WebSocket](https://github.com/gorilla/websocket) v1.5 |
| **AI (Claude)** | [Anthropic SDK](https://github.com/anthropics/anthropic-sdk-go) v1.26 |
| **AI (OpenAI/Deepseek)** | [OpenAI Go SDK](https://github.com/openai/openai-go) v3.22 |
| **Migrations** | [golang-migrate](https://github.com/golang-migrate/migrate) v4.19 |
| **Logging** | [Zap](https://github.com/uber-go/zap) v1.27 |
| **Config** | [Viper](https://github.com/spf13/viper) v1.21 |
| **Docs** | [Swagger/Swag](https://github.com/swaggo/swag) v1.16 |
| **Testing** | [Testify](https://github.com/stretchr/testify) v1.11, k6 |
| **File Storage** | [Tencent COS SDK](https://github.com/tencentyun/cos-go-sdk-v5) v0.7 |

## Docker Deployment

See [README-docker.md](README-docker.md) for the full Docker Compose deployment guide including:
- One-click multi-service startup
- Performance tuning for 10M+ users
- Production security checklist
- Backup and restore procedures

## License

MIT License. See [LICENSE](../LICENSE) for details.
