# Docker Compose 部署指南

本指南介绍如何使用 Docker Compose 一键部署 Greendit 后端服务。

## 前置要求

- Docker >= 20.10
- Docker Compose >= 2.0

## 快速开始

### 1. 配置环境变量

```bash
# 复制环境变量示例文件
cp .env.docker .env

# 编辑 .env 文件，修改必要的配置
# 特别注意修改：
# - JWT_SECRET (必填，生产环境请使用强密钥)
# - DB_PASSWORD
# - RABBITMQ_PASSWORD
# - CORS_ORIGINS (设置为你的前端域名)
```

### 2. 启动所有服务

```bash
# 构建并启动所有服务（后台运行）
docker compose up -d --build

# 或仅启动依赖服务（不启动 API）
docker compose up -d postgres redis rabbitmq
```

### 2.1 使用一键脚本（Linux）

项目提供了 `compose.greendit-infra.yaml` 对应的一键脚本：`scripts/start-infra-linux.sh`。

```bash
# 首次执行可先赋予权限
chmod +x ./scripts/start-infra-linux.sh

# 默认行为（不带参数）: 构建本地 API 镜像并启动整套服务
./scripts/start-infra-linux.sh
# 等价于
./scripts/start-infra-linux.sh up

# 仅停止容器（保留容器与网络，便于快速恢复）
./scripts/start-infra-linux.sh stop

# 停止并移除容器/网络（保留数据卷，不丢数据）
./scripts/start-infra-linux.sh down

# 查看服务状态
./scripts/start-infra-linux.sh ps
```

说明：
- `down` 内部未使用 `-v`，不会删除 PostgreSQL/Redis/RabbitMQ 数据卷。
- 如需彻底清空数据，请显式执行 `docker compose -f compose.greendit-infra.yaml down -v`（危险操作）。

### 3. 验证服务状态

```bash
# 查看所有服务状态
docker compose ps

# 查看服务日志
docker compose logs -f api
docker compose logs -f postgres
docker compose logs -f redis
docker compose logs -f rabbitmq
```

### 4. 访问服务

- **API 服务**: http://localhost:8080
- **健康检查**: http://localhost:8080/health
- **RabbitMQ 管理界面**: http://localhost:15672
  - 用户名: `greendit` (默认)
  - 密码: `greendit_secret` (默认)

## 服务架构

```
                    ┌─────────────────┐
                    │   Nginx/CDN     │
                    │  (可选反向代理)   │
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                    │   greendit-api  │
                    │    (Go 后端)     │
                    │   Port: 8080    │
                    └────────┬────────┘
                             │
         ┌───────────────────┼───────────────────┐
         │                   │                   │
┌────────▼────────┐ ┌────────▼────────┐ ┌────────▼────────┐
│    PostgreSQL   │ │      Redis      │ │    RabbitMQ     │
│  (主数据库)      │ │   (缓存服务)     │ │  (消息队列)      │
│  Port: 5432    │ │   Port: 6379    │ │   Port: 5672    │
└─────────────────┘ └─────────────────┘ └─────────────────┘
```

## 服务说明

### API 服务 (greendit-api)
- **端口**: 8080
- **健康检查**: `/health`
- **扩展性**: 支持水平扩展（通过 `API_REPLICAS` 变量）
- **功能**: Greendit 后端 REST API，内置多种异步 Worker

### PostgreSQL (数据库)
- **版本**: 17-alpine
- **端口**: 5432
- **性能优化**: 针对千万级用户进行了 OLTP 调优 (shared_buffers, max_connections 等)

### Redis (缓存)
- **版本**: 8-alpine (Preview)
- **端口**: 6379
- **策略**: allkeys-lru，针对高并发读写进行了吞吐量优化

### RabbitMQ (消息队列)
- **版本**: 3-management-alpine
- **端口**: 5672 (AMQP), 15672 (管理界面)
- **功能**: 异步处理中心，处理 Karma 聚合、社区统计同步、数据清理及推送

## 1000万用户级性能调优

系统现已预置千万级用户的支撑配置：

1. **多实例部署**: 默认启动 3 个 API 实例进行负载均衡。
2. **连接池容量**: `DB_MAX_OPEN_CONNS=1000`, `REDIS_POOL_SIZE=500`。
3. **大内存缓冲**: 数据库共享缓冲区 (4GB)，Redis 内存上限 (6GB)。
4. **异步高吞吐**: 开启了 RabbitMQ 预取优化 (`PREFETCH_COUNT=100`)。

使用该规格进行压力测试：
```bash
k6 run scripts/k6/stress_all.js --vus 1000 --duration 60s
```

## 环境变量配置

完整的环境变量说明请参考 `.env.docker` 文件，主要配置项：

| 变量名 | 必填 | 默认值 | 说明 |
|--------|------|--------|------|
| JWT_SECRET | 是 | - | JWT 签名密钥 |
| DB_PASSWORD | 否 | password | 数据库密码 |
| RABBITMQ_PASSWORD | 否 | greendit_secret | RabbitMQ 密码 |
| CORS_ORIGINS | 否 | http://localhost:3000 | 允许跨域的前端域名 |
| GIN_MODE | 否 | release | Gin 运行模式 |

## 初始管理员设置

首次部署后，使用 `cmd/admin` CLI 授予管理员权限：

```bash
# 在容器内执行
docker compose exec api /greendit-server-admin -username yourname -grant -confirm

# 或本地执行（需配置数据库连接）
go run ./cmd/admin -username yourname -grant -confirm
```

## 手动数据库迁移

服务启动时会自动执行迁移。如需手动操作：

```bash
# 在容器内执行
docker compose exec api /greendit-server-migrate up

# 或本地执行（需配置数据库连接）
go run ./cmd/migrate up
go run ./cmd/migrate version    # 查看当前版本
go run ./cmd/migrate step -- -1 # 回滚一步
```

完整 CLI 参考请查看 [README.md](README.md#数据库迁移)。

## 常用命令

```bash
# 启动所有服务
docker compose up -d

# 停止所有服务
docker compose down

# 重启 API 服务
docker compose restart api

# 重新构建并启动 API
docker compose up -d --build api

# 查看实时日志
docker compose logs -f

# 查看特定服务日志
docker compose logs -f api

# 进入容器调试
docker compose exec api sh
docker compose exec postgres psql -U postgres -d greendit

# 清理数据卷（会删除所有数据！）
docker compose down -v

# 查看资源使用情况
docker stats
```

## 生产环境部署

### 1. 安全配置

```bash
# 生成强密钥
openssl rand -base64 32  # 用于 JWT_SECRET
openssl rand -base64 16  # 用于数据库密码
```

### 2. 必要的修改

- 修改所有默认密码
- 设置 `GIN_MODE=release`
- 配置正确的 `CORS_ORIGINS`
- 不要暴露 RabbitMQ 管理端口 (15672)
- 使用防火墙限制数据库端口访问

### 3. 反向代理配置 (Nginx 示例)

```nginx
upstream greendit_api {
    server 127.0.0.1:8080;
    keepalive 32;
}

server {
    listen 443 ssl http2;
    server_name api.your-domain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://greendit_api;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";
        proxy_connect_timeout 30s;
        proxy_send_timeout 30s;
        proxy_read_timeout 30s;
    }
}
```

### 4. 多实例部署

```bash
# 启动多个 API 实例
docker compose up -d --scale api=3
```

## 数据备份

### PostgreSQL 备份

```bash
# 备份数据库
docker compose exec postgres pg_dump -U postgres greendit > backup.sql

# 恢复数据库
docker compose exec -T postgres psql -U postgres greendit < backup.sql
```

### Redis 备份

```bash
# 触发 RDB 快照
docker compose exec redis redis-cli BGSAVE

# 复制备份文件
docker cp greendit-redis:/data/dump.rdb ./redis-backup.rdb
```

## 故障排除

### API 无法连接数据库

1. 检查 PostgreSQL 是否启动：`docker compose ps postgres`
2. 查看 PostgreSQL 日志：`docker compose logs postgres`
3. 确认网络连接：`docker compose exec api ping postgres`

### RabbitMQ 连接超时

1. 检查 RabbitMQ 健康状态：`docker compose ps rabbitmq`
2. 等待 RabbitMQ 完全启动（可能需要 30 秒）
3. 查看日志：`docker compose logs rabbitmq`

### 内存不足

1. 检查资源使用：`docker stats`
2. 调整资源限制（在 compose.yaml 的 deploy.resources 中）
3. 减少连接池大小

### 日志文件过大

```bash
# 清理日志
docker compose logs --tail=100 > recent.log
truncate -s 0 /var/lib/docker/containers/*/*-json.log
```

## 更新部署

```bash
# 拉取最新代码后
git pull

# 重新构建并启动
docker compose up -d --build api

# 或完全重建
docker compose down
docker compose up -d --build
```
