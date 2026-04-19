# Docker 部署指南

本文档介绍如何使用 Docker 和 Docker Compose 部署 WXdown-Webserver v3.9。

## 前置要求

- Docker 20.10+
- Docker Compose 2.0+

## 快速开始

### 1. 准备配置文件

```bash
# 复制配置示例文件
cp config/config.yaml.example config/config.yaml

# 编辑配置文件（至少修改 JWT 密钥）
vim config/config.yaml
```

### 2. 使用 Docker Compose 启动

```bash
# 在项目根目录执行
cd docker
docker-compose up -d
```

服务将在 `http://localhost:8080` 启动。

### 3. 查看日志

```bash
docker-compose logs -f wxdown-webserver-v3
```

### 4. 停止服务

```bash
docker-compose down
```

## 使用 Dockerfile 单独构建

### 构建镜像

```bash
# 在项目根目录执行
docker build -f docker/Dockerfile -t wxdown-webserver:v3.9 .
```

### 运行容器

```bash
docker run -d \
  --name wxdown-webserver-v3 \
  -p 8080:8080 \
  -v $(pwd)/data:/app/data \
  -v $(pwd)/config/config.yaml:/app/config/config.yaml:ro \
  -v $(pwd)/logs:/app/logs \
  -e GIN_MODE=release \
  wxdown-webserver:v3.9
```

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `GIN_MODE` | Gin 运行模式 | `release` |
| `TZ` | 时区设置 | `Asia/Shanghai` |

## 数据持久化

以下目录建议挂载为卷以持久化数据：

- `/home/wxdown/data` - 用户数据和下载的文章
- `/home/wxdown/logs` - 日志文件
- `/home/wxdown/config/config.yaml` - 配置文件（只读）

## HTML 转 PDF（wkhtmltopdf）

运行阶段基于 **Debian bookworm-slim**，构建镜像时已通过 **`apt install wkhtmltopdf`** 自动安装，并附带常用字体包（`fonts-dejavu-core`、`fonts-freefont-ttf`、`fonts-droid-fallback`）。容器内可执行文件一般在 `/usr/bin/wkhtmltopdf`。

应用配置里 **`converter.pdf.path` 留空** 即可使用系统 PATH 中的 `wkhtmltopdf`（与本地非容器部署一致）。

> 说明：曾使用 Alpine 作为运行镜像时，官方仓库已移除 `wkhtmltopdf` 包；当前 Dockerfile 改为 Debian，以便一条 `apt` 命令稳定安装，且与 **CGO + SQLite** 的 glibc 链接方式一致。

## 健康检查

容器包含健康检查，默认请求 **`GET /health`**（不是 `/api/health`）：

```bash
# 手动检查健康状态
docker inspect --format='{{.State.Health.Status}}' wxdown-webserver-v3
```

## 故障排查

### 查看容器日志

```bash
docker logs wxdown-webserver-v3
docker logs -f wxdown-webserver-v3  # 实时查看
```

### 进入容器调试

```bash
docker exec -it wxdown-webserver-v3 sh
```

### 检查配置文件

```bash
docker exec wxdown-webserver-v3 cat /home/wxdown/config/config.yaml
```

## 生产环境建议

1. **使用 Docker Compose 的 override 文件**：
   ```bash
   # 创建 docker-compose.prod.yml
   # 覆盖生产环境特定配置
   docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
   ```

2. **配置资源限制**：
   - 已在 `docker-compose.yml` 中配置了默认的 CPU / 内存限制
   - 可根据实际需求在 `deploy.resources` 下进行调整

3. **使用外部数据库**：
   - 修改配置文件使用 PostgreSQL
   - 确保数据库容器和网络配置正确

4. **配置反向代理**：
   - 使用 Nginx 或 Traefik 作为反向代理
   - 配置 SSL/TLS 证书

5. **备份数据**：
   ```bash
   # 备份数据目录
   docker exec wxdown-webserver-v3 tar -czf /tmp/backup.tar.gz /home/wxdown/data
   docker cp wxdown-webserver-v3:/tmp/backup.tar.gz ./backup.tar.gz
   ```

## 更新镜像

```bash
# 拉取最新镜像
docker pull your-registry/wxdown-webserver:v3.9

# 停止并删除旧容器
docker-compose down

# 启动新容器
docker-compose up -d
```

## 多架构支持

Dockerfile 支持以下架构：
- linux/amd64
- linux/arm64

构建多架构镜像：

```bash
docker buildx build --platform linux/amd64,linux/arm64 \
  -f docker/Dockerfile \
  -t wxdown-webserver:v3.9 \
  --push .
```

