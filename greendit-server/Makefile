# Greendit Makefile

.PHONY: help dev up down logs migrate test verify-guardrails verify-min verify-full smoke stress stress-all endpoint-max endpoint-max-all build

BASE_URL ?= http://localhost:8080
REPORT_DIR ?= reports/k6

ifeq ($(OS),Windows_NT)
MKDIR_REPORT = powershell -NoProfile -Command "New-Item -ItemType Directory -Force '$(REPORT_DIR)' | Out-Null"
else
MKDIR_REPORT = mkdir -p $(REPORT_DIR)
endif

# 默认帮助
help:
	@echo "Greendit Server 开发管理命令:"
	@echo "  make dev      - 一键启动开发环境 (Docker基础架构 + 本地应用)"
	@echo "  make up       - 在 Docker 中启动所有服务 (包含 API)"
	@echo "  make down     - 停止并移除所有容器"
	@echo "  make logs     - 查看所有容器日志"
	@echo "  make migrate  - 执行数据库迁移"
	@echo "  make test     - 运行所有单元测试"
	@echo "  make verify-guardrails - 运行阶段6架构守卫检查"
	@echo "  make verify-min - 运行最小质量护栏验证（阶段0）"
	@echo "  make verify-full - 运行全量测试验证（阶段0）"
	@echo "  make smoke    - 运行 k6 API 冒烟测试"
	@echo "  make stress   - 运行 k6 API 压力测试"
	@echo "  make stress-all - 运行 k6 全 API 压力测试"
	@echo "  make endpoint-max - 运行 k6 单接口上限压测（open model）"
	@echo "  make endpoint-max-all - 运行 k6 全接口依次上限压测（一键）"
	@echo "  make build    - 构建二进制文件"

# 一键开发环境 (推荐)
dev:
ifeq ($(OS),Windows_NT)
	@powershell ./scripts/start.ps1
else
	@./scripts/start.sh
endif

# Docker 全量启动
up:
	docker compose up -d --build

# 停止
down:
	docker compose down

# 日志
logs:
	docker compose logs -f

# 迁移
migrate:
	go run ./cmd/migrate up

# 测试
test:
	go test ./... -cover

# 阶段6：架构守卫（CI阻断）
verify-guardrails:
	go test ./internal/guardrails -count=1

# 阶段0：最小质量护栏验证（建议CI阻断）
verify-min:
	go test ./internal/guardrails -count=1
	go test ./internal/api/handlers/... ./internal/infra/cache/... ./internal/infra/queue/... -count=1

# 阶段0：全量验证（建议CI非阻断，待已知失败修复后再转阻断）
verify-full:
	go test ./...

# 冒烟测试
smoke:
	@$(MKDIR_REPORT)
	k6 run -e BASE_URL=$(BASE_URL) --summary-export=$(REPORT_DIR)/smoke-summary.json --out json=$(REPORT_DIR)/smoke-metrics.json scripts/k6/smoke.js
	go run ./cmd/k6report -in $(REPORT_DIR)/smoke-summary.json -out $(REPORT_DIR)/smoke-report.md -title "k6 Smoke Report"

# 压力测试
stress:
	@$(MKDIR_REPORT)
	k6 run -e BASE_URL=$(BASE_URL) --summary-export=$(REPORT_DIR)/stress-summary.json --out json=$(REPORT_DIR)/stress-metrics.json scripts/k6/stress.js
	go run ./cmd/k6report -in $(REPORT_DIR)/stress-summary.json -out $(REPORT_DIR)/stress-report.md -title "k6 Stress Report"

# 全 API 压力测试
stress-all:
	@$(MKDIR_REPORT)
	k6 run -e BASE_URL=$(BASE_URL) --summary-export=$(REPORT_DIR)/stress-all-summary.json --out json=$(REPORT_DIR)/stress-all-metrics.json scripts/k6/stress_all.js
	go run ./cmd/k6report -in $(REPORT_DIR)/stress-all-summary.json -out $(REPORT_DIR)/stress-all-report.md -title "k6 Full API Stress Report"

# 单接口上限压测（open model）
endpoint-max:
	@$(MKDIR_REPORT)
	k6 run -e BASE_URL=$(BASE_URL) --summary-export=$(REPORT_DIR)/endpoint-max-summary.json --out json=$(REPORT_DIR)/endpoint-max-metrics.json scripts/k6/endpoint_max.js
	go run ./cmd/k6report -in $(REPORT_DIR)/endpoint-max-summary.json -out $(REPORT_DIR)/endpoint-max-report.md -title "k6 Endpoint Max Report"

# 全接口依次上限压测（一键）
endpoint-max-all:
ifeq ($(OS),Windows_NT)
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/k6/run_endpoint_max_all.ps1 -BaseUrl $(BASE_URL)
else
	bash scripts/k6/run_endpoint_max_all.sh --base-url $(BASE_URL)
endif

# 编译
build:
	CGO_ENABLED=0 go build -o bin/server cmd/server/main.go
