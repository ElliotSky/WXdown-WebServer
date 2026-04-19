# WXdown-Webserver v3.9 Dockerfile
# 多阶段构建：Go 与运行时使用 Debian bookworm，便于 apt 安装 wkhtmltopdf（Alpine 已移除该包）

# ==================== 构建阶段 ====================
FROM golang:1.23-bookworm AS builder

LABEL maintainer="WXdown-Webserver"
LABEL description="微信公众号文章离线保存系统"

WORKDIR /build

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG WXDOWN_VERSION=3.9

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=sum.golang.org

# go-sqlite3 需要 CGO + SQLite 开发库
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc libc6-dev libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build \
    -ldflags="-w -s -X main.version=${WXDOWN_VERSION}" \
    -o wxdown-server \
    cmd/server/main.go

# ==================== 前端构建阶段 ====================
FROM node:18-alpine AS frontend-builder

WORKDIR /frontend

COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

# ==================== 运行阶段 ====================
FROM debian:bookworm-slim

LABEL maintainer="WXdown-Webserver"
LABEL version="3.9"

# 运行时：SQLite、wkhtmltopdf（HTML→PDF）、字体、健康检查用 wget
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    tzdata \
    wget \
    libsqlite3-0 \
    wkhtmltopdf \
    fonts-dejavu-core \
    fonts-freefont-ttf \
    fonts-droid-fallback \
    && rm -rf /var/lib/apt/lists/* \
    && update-ca-certificates

# 与数据卷权限常见约定一致：uid/gid 1000
RUN groupadd --gid 1000 wxdown && \
    useradd --uid 1000 --gid wxdown --shell /usr/sbin/nologin --home-dir /home/wxdown --create-home wxdown

WORKDIR /home/wxdown

COPY --from=builder /build/wxdown-server /home/wxdown/wxdown-server
COPY --from=frontend-builder --chown=wxdown:wxdown /frontend/dist /home/wxdown/web/dist
COPY --chown=wxdown:wxdown config/config.yaml.example /home/wxdown/config/config.yaml.example

RUN mkdir -p /home/wxdown/data /home/wxdown/logs /home/wxdown/config && \
    chown -R wxdown:wxdown /home/wxdown

USER wxdown

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO /dev/null http://127.0.0.1:8080/health || exit 1

CMD ["./wxdown-server"]
