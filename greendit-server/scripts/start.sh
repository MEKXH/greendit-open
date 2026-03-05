#!/bin/bash

# Greendit 一键启动脚本 (Bash)
# 职责：环境检查、启动依赖、运行迁移、启动应用

set -e

# 颜色定义
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}===============================================================${NC}"
echo -e "${GREEN}          Greendit Server 一键启动工具 v2.0                    ${NC}"
echo -e "${GREEN}===============================================================${NC}"

# 1. 检查 .env 文件
if [ ! -f .env ]; then
    echo -e "${YELLOW}[*] 未发现 .env 文件，正在从 .env.example 复制...${NC}"
    cp .env.example .env
    echo -e "${RED}[!] 请检查 .env 文件中的配置后再继续。${NC}"
fi

# 2. 检查依赖
if ! command -v docker &> /dev/null; then
    echo -e "${RED}[ERROR] 未发现 Docker，请先安装 Docker。${NC}"
    exit 1
fi

# 3. 启动基础架构
echo -e "${GREEN}[*] 正在启动基础架构容器...${NC}"
docker compose up -d postgres redis rabbitmq

# 4. 等待数据库就绪
echo -e "${GREEN}[*] 正在等待数据库就绪...${NC}"
MAX_RETRIES=20
RETRY_COUNT=0
until docker compose exec -T postgres pg_isready -U postgres &> /dev/null; do
  RETRY_COUNT=$((RETRY_COUNT+1))
  if [ $RETRY_COUNT -ge $MAX_RETRIES ]; then
    echo -e "${RED}[ERROR] 等待数据库超时，请检查容器状态。${NC}"
    exit 1
  fi
  echo -e "${YELLOW}   ...等待中 ($RETRY_COUNT/$MAX_RETRIES)...${NC}"
  sleep 3
done
echo -e "${GREEN}   ✅ 数据库已就绪${NC}"

# 5. 运行数据库迁移
echo -e "${GREEN}[*] 正在执行数据库迁移...${NC}"
go run ./cmd/migrate up
echo -e "${GREEN}   ✅ 迁移完成${NC}"

# 6. 启动应用
echo -e "${GREEN}[*] 正在启动 Greendit Server...${NC}"
echo "---------------------------------------------------------------"
go run ./cmd/server/main.go
