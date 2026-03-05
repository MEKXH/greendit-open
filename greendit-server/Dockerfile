# 构建阶段
FROM golang:1.26-alpine AS builder

# 设置构建参数
ARG VERSION="dev"
ARG GOPROXY="https://proxy.golang.com.cn|https://goproxy.cn|https://proxy.golang.org|direct"

# 设置工作目录
WORKDIR /app

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 配置 Go 代理 (可选)
ENV GOPROXY=$GOPROXY

# 复制 go mod 文件以利用缓存
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# 复制源代码
COPY . .

# 构建应用
# -w -s 减少二进制大小
# version 注入构建信息
RUN CGO_ENABLED=0 GOOS=linux go build \
    -tags=sonic \
    -ldflags="-w -s -X 'main.version=${VERSION}' -X 'main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" \
    -o main \
    cmd/server/main.go

# 运行阶段
FROM alpine:3.20

# 设置时区
ENV TZ=Asia/Shanghai

# 添加非 root 用户以增强安全性
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# 安装运行时依赖
# curl 用于健康检查
RUN apk --no-cache add ca-certificates tzdata curl && \
    ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone && \
    rm -rf /var/cache/apk/*

# 创建应用目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 更改所有权
RUN chown -R appuser:appgroup /app

# 切换到非 root 用户
USER appuser

# 暴露端口 (默认 8080)
EXPOSE 8080

# 健康检查 (使用 Go 的健康检查接口)
HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
    CMD curl -fsS http://localhost:8080/health || exit 1

# 启动命令
ENTRYPOINT ["./main"]
