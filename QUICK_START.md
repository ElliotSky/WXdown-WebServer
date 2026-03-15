# 快速开始指南

> 本文档提供5分钟快速启动项目的详细步骤。如需了解更多开发细节，请查看 [开发文档](docs/DEVELOPMENT.md)。

## 📋 前置要求

- **Go** 1.22+ (推荐 1.23)
- **Node.js** 18+
- **SQLite3**
- **wkhtmltopdf** (可选，用于PDF转换)
- **pandoc** (可选，用于Word转换)

## 🚀 快速启动

### 步骤 1: 准备配置文件

```bash
# 复制配置示例文件
cp config/config.yaml.example config/config.yaml

# 编辑配置文件（至少修改JWT密钥）
vim config/config.yaml  # 或使用你喜欢的编辑器
```

**必须修改的配置项：**
- `jwt.secret`: JWT密钥（生产环境必须修改）
- `storage.root_path`: 数据存储路径（可选）
- `server.port`: 服务端口（可选，默认8080）

### 步骤 2: 安装前端依赖

```bash
cd web
npm install
```

### 步骤 3: 启动后端服务

**在项目根目录执行：**

```bash
# 返回项目根目录（如果当前在web目录）
cd ..

# 启动后端服务
go run cmd/server/main.go
```

后端将在 `http://localhost:8080` 启动

### 步骤 4: 启动前端服务

**在新终端窗口执行：**

```bash
cd web
npm run dev
```

前端将在 `http://localhost:5173` 启动

### 步骤 5: 访问系统

打开浏览器访问：**http://localhost:5173**

**默认管理员账号：**
- 用户名：`admin`
- 密码：`admin123`

⚠️ **首次登录后请立即修改密码！**

## 🔧 开发模式

### 后端热重载（推荐使用 air）

```bash
# 安装 air
go install github.com/cosmtrek/air@latest

# 在项目根目录运行
air
```

### 前端热重载

前端使用 Vite，已自动支持热重载：

```bash
cd web
npm run dev
```

## 📦 生产构建

### 构建后端

```bash
# 在项目根目录
go build -ldflags "-s -w" -o wxdown-server cmd/server/main.go
```

### 构建前端

```bash
cd web
npm run build
```

构建产物在 `web/dist/` 目录

## 🐳 Docker部署

```bash
cd docker
docker-compose up -d
```

详细部署说明请参考 [部署文档](docs/DEPLOYMENT.md)

## ❓ 常见问题

### Q: npm install 失败？

**A:** 检查 Node.js 版本，需要 18+：

```bash
node --version
npm --version

# 如果版本过低，需要升级 Node.js
# macOS: brew install node@18
# Linux: 使用 nvm 或从官网下载
```

### Q: vite: not found？

**A:** 需要先安装依赖：

```bash
cd web
npm install
```

### Q: go run 找不到文件？

**A:** 确保在项目根目录执行，不是 web 目录：

```bash
# 确认当前目录
pwd

# 如果不在项目根目录，切换到根目录
cd /path/to/WXdown-Webserver-v3  # 替换为你的实际路径
go run cmd/server/main.go
```

### Q: 数据库文件在哪里？

**A:** 根据配置文件中的 `database.sqlite_path`，默认在 `./data/wxdown.db`

首次运行会自动创建数据库文件。

### Q: 端口被占用？

**A:** 修改 `config/config.yaml` 中的 `server.port`：

```yaml
server:
  port: 8080  # 改为其他端口，如 8081
```

### Q: PDF转换失败？

**A:** 检查是否安装了 wkhtmltopdf：

```bash
# 检查是否安装
which wkhtmltopdf

# 如果未安装，需要安装：
# macOS: brew install wkhtmltopdf
# Ubuntu: sudo apt-get install wkhtmltopdf
# Windows: 从官网下载安装包
```

### Q: WebSocket连接失败？

**A:** 检查以下项：

1. 后端服务是否正常启动
2. 防火墙设置是否允许 WebSocket 连接
3. 如果使用 Nginx 反向代理，检查 WebSocket 配置（参考 [部署文档](docs/DEPLOYMENT.md)）

### Q: 如何添加新用户？

**A:** 首次启动后，使用默认管理员账号登录，在用户管理页面添加新用户。

## 📚 下一步

- 📖 查看 [开发文档](docs/DEVELOPMENT.md) 了解详细开发文档
- 📖 查看 [API文档](docs/API.md) 了解API接口
- 📖 查看 [前端指南](docs/FRONTEND_GUIDE.md) 了解前端开发
- 📖 查看 [架构设计](docs/ARCHITECTURE.md) 了解系统架构

## 🆘 获取帮助

- 📖 查看文档：`docs/` 目录
- 🐛 提交 Issue：[GitHub Issues](https://github.com/your-repo/issues)
- 💬 讨论交流：[GitHub Discussions](https://github.com/your-repo/discussions)
