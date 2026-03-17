# WXdown-Webserver v3.0 Dockerfile
# 多阶段构建，优化镜像大小

# ==================== 构建阶段 ====================
FROM golang:1.23-alpine AS builder

LABEL maintainer="WXdown-Webserver"
LABEL description="微信公众号文章离线保存系统"

WORKDIR /build

# 多架构构建参数（配合 buildx 使用）
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG WXDOWN_VERSION=3.0

# 安装必要的构建工具
RUN apk add --no-cache git make gcc musl-dev

# 复制 go mod 文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建应用（禁用 CGO，静态链接）
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags="-w -s -X main.version=${WXDOWN_VERSION}" \
    -o wxdown-server \
    cmd/server/main.go

# ==================== 前端构建阶段 ====================
FROM node:18-alpine AS frontend-builder

WORKDIR /frontend

# 复制前端文件
COPY web/package.json web/package-lock.json ./
RUN npm ci --only=production

COPY web/ ./
RUN npm run build

# ==================== 运行阶段 ====================
FROM alpine:latest

LABEL maintainer="WXdown-Webserver"
LABEL version="3.0"

# 安装必要的运行时依赖
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    wget \
    wkhtmltopdf \
    ttf-dejavu \
    ttf-droid \
    ttf-freefont \
    && update-ca-certificates

# 创建应用用户和组
RUN addgroup -g 1000 wxdown && \
    adduser -D -u 1000 -G wxdown wxdown

WORKDIR /home/wxdown

# 从构建阶段复制二进制文件
COPY --from=builder /build/wxdown-server /home/wxdown/wxdown-server

# 从前端构建阶段复制静态文件
COPY --from=frontend-builder --chown=wxdown:wxdown /frontend/dist /home/wxdown/web/dist

# 复制配置文件示例
COPY --chown=wxdown:wxdown config/config.yaml.example /home/wxdown/config/config.yaml.example

# 创建必要的目录
RUN mkdir -p /home/wxdown/data /home/wxdown/logs /home/wxdown/config && \
    chown -R wxdown:wxdown /home/wxdown

# 切换到非root用户
USER wxdown

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1

# 启动应用
CMD ["./wxdown-server"]

