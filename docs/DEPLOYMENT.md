# 部署文档

> 本文档面向**运维人员**：提供开发环境、生产环境和Docker部署的详细指南。

## 📑 目录
1. [开发环境部署](#开发环境部署)
2. [生产环境部署](#生产环境部署)
3. [Docker部署](#docker部署)
4. [Nginx配置](#nginx配置)
5. [常见问题](#常见问题)

## 开发环境部署

### 前置要求
- Go 1.22+
- Node.js 18+
- SQLite3
- wkhtmltopdf (可选)
- pandoc (可选)

### 步骤

1. **克隆项目**
```bash
cd /home/ter/WXdown-Webserver-v3
```

2. **后端启动**
```bash
# 安装Go依赖
go mod download

# 复制配置文件
cp config/config.yaml.example config/config.yaml

# 编辑配置文件
vim config/config.yaml

# 运行
go run cmd/server/main.go
```

3. **前端启动**
```bash
cd web
npm install
npm run dev
```

4. **访问**
- 前端: http://localhost:5173
- 后端API: http://localhost:8080

## 生产环境部署

### 编译

1. **编译后端**
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o wxdown-server cmd/server/main.go

# Windows
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o wxdown-server.exe cmd/server/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o wxdown-server cmd/server/main.go
```

2. **构建前端**
```bash
cd web
npm install
npm run build
# 输出在 web/dist 目录
```

### 部署结构

```
/opt/wxdown/
├── wxdown-server          # 可执行文件
├── config.yaml            # 配置文件
├── data/                  # 数据目录
│   ├── wxdown.db         # 数据库文件
│   └── user1/            # 用户数据
├── web/                   # 前端静态文件
│   └── dist/
└── logs/                  # 日志目录
```

### 使用systemd管理

创建服务文件 `/etc/systemd/system/wxdown.service`:

```ini
[Unit]
Description=WXdown WebServer
After=network.target

[Service]
Type=simple
User=wxdown
WorkingDirectory=/opt/wxdown
ExecStart=/opt/wxdown/wxdown-server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务:
```bash
sudo systemctl daemon-reload
sudo systemctl enable wxdown
sudo systemctl start wxdown
sudo systemctl status wxdown
```

## Docker部署

### 使用Docker Compose

1. **创建docker-compose.yml**
```yaml
version: '3.8'

services:
  wxdown:
    build:
      context: .
      dockerfile: docker/Dockerfile
    container_name: wxdown
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data
      - ./config.yaml:/app/config.yaml
      - ./logs:/app/logs
    environment:
      - GIN_MODE=release
    restart: unless-stopped
    networks:
      - wxdown-network

networks:
  wxdown-network:
    driver: bridge
```

2. **启动**
```bash
docker-compose up -d
```

3. **查看日志**
```bash
docker-compose logs -f wxdown
```

### 构建Docker镜像

```bash
docker build -f docker/Dockerfile -t wxdown:latest .
```

## Nginx配置

### 基础配置

```nginx
server {
    listen 80;
    server_name wxdown.example.com;

    # 前端静态文件
    location / {
        root /opt/wxdown/web/dist;
        try_files $uri $uri/ /index.html;
    }

    # API代理
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # WebSocket代理
    location /ws {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
    }

    # 用户文件访问（需要认证）
    location /files/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### HTTPS配置

```nginx
server {
    listen 443 ssl http2;
    server_name wxdown.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # ... 其他配置同上
}

# HTTP重定向到HTTPS
server {
    listen 80;
    server_name wxdown.example.com;
    return 301 https://$server_name$request_uri;
}
```

### 根路径代理（重要）

如果配置了 `base_path: "/wxdown"`，Nginx配置如下：

```nginx
location /wxdown/ {
    proxy_pass http://127.0.0.1:8080/wxdown/;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    
    # WebSocket支持
    proxy_http_version 1.1;
    proxy_set_header Upgrade $http_upgrade;
    proxy_set_header Connection "upgrade";
}
```

## 常见问题

### 1. 端口被占用

```bash
# 查看端口占用
lsof -i :8080
# 或
netstat -tlnp | grep 8080

# 修改配置文件中的端口
vim config/config.yaml
```

### 2. 数据库文件权限问题

```bash
# 确保数据库文件有写权限
chmod 644 data/wxdown.db
chown wxdown:wxdown data/wxdown.db
```

### 3. PDF转换失败

- 检查wkhtmltopdf是否安装
- 检查字体是否安装（中文显示）
- 查看日志获取详细错误信息

### 4. WebSocket连接失败

- 检查Nginx配置是否正确
- 检查防火墙设置
- 检查代理配置

### 5. 用户数据隔离问题

- 确保每个用户的数据目录权限正确
- 检查JWT token是否正确传递
- 查看日志确认用户ID

## 性能优化

### 1. 数据库优化

```sql
-- 创建索引
CREATE INDEX idx_articles_user_id ON articles(user_id);
CREATE INDEX idx_articles_created_at ON articles(created_at);
CREATE INDEX idx_tasks_user_id ON tasks(user_id);
CREATE INDEX idx_tasks_status ON tasks(status);
```

### 2. Nginx优化

```nginx
# 启用gzip压缩
gzip on;
gzip_types text/plain text/css application/json application/javascript text/xml application/xml;

# 静态文件缓存
location ~* \.(jpg|jpeg|png|gif|ico|css|js)$ {
    expires 30d;
    add_header Cache-Control "public, immutable";
}
```

### 3. 系统资源

- 根据并发数调整下载线程数
- 监控内存和CPU使用
- 定期清理过期任务数据

## 📚 相关文档

- [快速开始](../QUICK_START.md) - 快速启动指南
- [开发文档](DEVELOPMENT.md) - 开发环境配置
- [架构设计](ARCHITECTURE.md) - 系统架构和扩展性设计
- [项目总结](SUMMARY.md) - 项目概览和文档导航

