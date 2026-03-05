# Greendit 一键启动脚本 (Windows PowerShell)
# 职责：环境检查、启动依赖、运行迁移、启动应用

$ErrorActionPreference = "Stop"

# 1. 标题输出
Write-Host "===============================================================" -ForegroundColor Cyan
Write-Host "          Greendit Server 一键启动工具 v2.0" -ForegroundColor Cyan
Write-Host "===============================================================" -ForegroundColor Cyan

# 2. 检查 .env 文件
if (-not (Test-Path ".env")) {
    Write-Host "[*] 未发现 .env 文件，正在从 .env.example 复制..." -ForegroundColor Yellow
    Copy-Item ".env.example" ".env"
    Write-Host "[!] 请检查 .env 文件中的配置（特别是密码和秘钥）后再继续。" -ForegroundColor Red
    # 这里不退出，尝试继续
}

# 3. 检查 Docker 依赖
Write-Host "[*] 正在检查依赖..." -ForegroundColor Gray
if (-not (Get-Command "docker" -ErrorAction SilentlyContinue)) {
    Write-Host "[ERROR] 未发现 Docker，请先安装 Docker Desktop。" -ForegroundColor Red
    exit 1
}

# 4. 启动基础架构 (Postgres, Redis, RabbitMQ)
Write-Host "[*] 正在启动基础架构容器..." -ForegroundColor Gray
docker compose up -d postgres redis rabbitmq

# 5. 等待数据库就绪
Write-Host "[*] 正在等待数据库就绪..." -ForegroundColor Gray
$retries = 10
while ($retries -gt 0) {
    $check = docker compose exec -T postgres pg_isready -U postgres 2>$null
    if ($LASTEXITCODE -eq 0) {
        Write-Host "   ✅ 数据库已就绪" -ForegroundColor Green
        break
    }
    Write-Host "   ...等待中 ($retries)" -ForegroundColor Gray
    Start-Sleep -Seconds 3
    $retries--
}

if ($retries -eq 0) {
    Write-Host "[ERROR] 数据库启动超时，请检查 Docker 日志。" -ForegroundColor Red
    exit 1
}

# 6. 运行数据库迁移
Write-Host "[*] 正在执行数据库迁移..." -ForegroundColor Gray
go run ./cmd/migrate up
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] 数据库迁移失败。" -ForegroundColor Red
    exit 1
}
Write-Host "   ✅ 迁移完成" -ForegroundColor Green

# 7. 启动应用
Write-Host "[*] 正在启动 Greendit Server..." -ForegroundColor Gray
Write-Host "---------------------------------------------------------------" -ForegroundColor Gray
go run ./cmd/server/main.go
