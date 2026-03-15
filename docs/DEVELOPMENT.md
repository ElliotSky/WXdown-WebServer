# WXdown-Webserver v3.0 开发文档

> 本文档面向**开发者**：提供技术架构、API设计、数据库设计、核心功能实现和开发工作流等详细技术信息。

## 📑 目录
1. [技术架构](#技术架构)
2. [项目结构详解](#项目结构详解)
3. [API设计](#api设计)
4. [数据库设计](#数据库设计)
5. [核心功能实现](#核心功能实现)
6. [开发规范](#开发规范)
7. [部署指南](#部署指南)

## 技术架构

### 整体架构

```
┌─────────────────┐
│   Nginx (反向代理) │
└────────┬────────┘
         │
┌────────▼────────┐
│  Gin Web Server  │
│  (HTTP + WS)     │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
┌───▼───┐ ┌──▼────┐
│Service│ │Repository│
│ Layer │ │  Layer   │
└───┬───┘ └──┬────┘
    │        │
┌───▼────────▼───┐
│   Database      │
│  (SQLite/PG)   │
└────────────────┘
```

### 技术选型说明

#### 后端框架：Gin
- **优势**：
  - 高性能，基于httprouter
  - 中间件支持完善
  - 路由参数支持好
  - 社区活跃，文档完善
- **替代方案**：Echo, Fiber

#### 数据库：SQLite + GORM
- **SQLite优势**：
  - 零配置，单文件数据库
  - 适合单机部署
  - 性能优秀（读多写少场景）
- **GORM优势**：
  - 自动迁移
  - 链式查询
  - 关联查询方便
- **生产环境可选**：PostgreSQL（多实例部署）

#### 前端：React + TypeScript + Ant Design
- **React 18**：最新特性，并发渲染
- **TypeScript**：类型安全
- **Ant Design 5.x**：企业级UI组件库
- **Vite**：极速构建工具

## 项目结构详解

### cmd/server/main.go
应用程序入口点，负责：
- 加载配置
- 初始化数据库
- 注册路由
- 启动HTTP和WebSocket服务
- 优雅关闭

### internal/api/
API层，处理HTTP请求：
- `handlers/`：请求处理器
  - `user_handler.go`：用户相关
  - `article_handler.go`：文章相关
  - `download_handler.go`：下载相关
  - `task_handler.go`：任务相关
- `middleware/`：中间件
  - `auth.go`：JWT认证
  - `cors.go`：跨域处理
  - `logging.go`：日志记录
  - `recovery.go`：错误恢复
- `routes/`：路由定义
  - `api.go`：API路由
  - `websocket.go`：WebSocket路由

### internal/service/
业务逻辑层：
- `download/`：下载服务
  - `html_downloader.go`：HTML下载
  - `resource_downloader.go`：资源下载（图片、音频、视频）
  - `converter.go`：格式转换（PDF、Word）
- `user/`：用户服务
  - `user_service.go`：用户CRUD、认证
- `article/`：文章服务
  - `article_service.go`：文章管理
- `task/`：任务管理
  - `task_service.go`：任务创建、查询、更新
  - `task_queue.go`：任务队列

### internal/repository/
数据访问层，封装数据库操作：
- `user.go`：用户数据访问
- `article.go`：文章数据访问
- `task.go`：任务数据访问

### internal/model/
数据模型定义：
- `user.go`：用户模型
- `article.go`：文章模型
- `task.go`：任务模型

### pkg/
可复用的公共包：
- `auth/`：JWT认证
- `downloader/`：下载器（可复用旧版代码）
- `parser/`：HTML解析器（可复用旧版代码）
- `converter/`：格式转换器（可复用旧版代码）
- `utils/`：工具函数（可复用旧版代码）

## API设计

### 认证相关

#### POST /api/v1/auth/login
用户登录
```json
Request:
{
  "username": "string",
  "password": "string"
}

Response:
{
  "code": 200,
  "data": {
    "token": "jwt_token",
    "refresh_token": "refresh_token",
    "expires_in": 3600
  }
}
```

#### POST /api/v1/auth/refresh
刷新Token
```json
Request:
{
  "refresh_token": "string"
}
```

#### GET /api/v1/auth/userinfo
获取当前用户信息

### 文章相关

#### POST /api/v1/articles/download
下载文章
```json
Request:
{
  "url": "string",
  "folder": "string (可选)"
}

Response:
{
  "code": 200,
  "data": {
    "task_id": "string"
  }
}
```

#### POST /api/v1/articles/batch-download
批量下载
```json
Request:
{
  "urls": ["string"],
  "folder": "string (可选)"
}
```

#### GET /api/v1/articles
获取文章列表
```
Query参数:
- page: int (默认1)
- page_size: int (默认20)
- folder: string (可选)
- keyword: string (可选)
```

#### GET /api/v1/articles/:id
获取文章详情

#### DELETE /api/v1/articles/:id
删除文章

### 用户管理相关（管理员）

#### GET /api/v1/users
获取用户列表（需要管理员权限）
```
Query参数:
- page: int (默认1)
- page_size: int (默认20)
- keyword: string (可选，搜索用户名)
```

#### POST /api/v1/users
创建用户（需要管理员权限）
```json
Request:
{
  "username": "string",
  "password": "string",
  "email": "string (可选)",
  "role": "user|admin (默认user)"
}
```

#### PUT /api/v1/users/:id
更新用户（需要管理员权限）
```json
Request:
{
  "email": "string (可选)",
  "role": "user|admin (可选)"
}
```

#### POST /api/v1/users/:id/reset-password
重置用户密码（需要管理员权限）
```json
Request:
{
  "password": "string"
}
```

#### DELETE /api/v1/users/:id
删除用户（需要管理员权限）

**注意**：不能删除当前登录的管理员账号

### 任务相关

#### GET /api/v1/tasks
获取任务列表
```
Query参数:
- status: string (pending/running/completed/failed)
- page: int
- page_size: int
```

#### GET /api/v1/tasks/:id
获取任务详情

#### DELETE /api/v1/tasks/:id
取消/删除任务

### 文件管理

#### GET /api/v1/files
获取文件列表
```
Query参数:
- path: string (相对路径)
```

#### DELETE /api/v1/files
删除文件/文件夹

### WebSocket

#### WS /ws
WebSocket连接，用于实时推送：
- 下载进度更新
- 任务状态变更
- 错误通知

消息格式：
```json
{
  "type": "task_progress|task_completed|task_failed|error",
  "data": {}
}
```

## 数据库设计

### users 表
```sql
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    email VARCHAR(100),
    role VARCHAR(20) DEFAULT 'user', -- user, admin
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### articles 表
```sql
CREATE TABLE articles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title VARCHAR(500) NOT NULL,
    author VARCHAR(100),
    publish_time DATETIME,
    original_url TEXT NOT NULL,
    local_path TEXT NOT NULL,
    folder VARCHAR(255),
    file_size INTEGER,
    has_pdf BOOLEAN DEFAULT 0,
    has_word BOOLEAN DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_user_id ON articles(user_id);
CREATE INDEX idx_folder ON articles(folder);
CREATE INDEX idx_created_at ON articles(created_at);
```

### tasks 表
```sql
CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    task_type VARCHAR(20) NOT NULL, -- download, convert
    status VARCHAR(20) DEFAULT 'pending', -- pending, running, completed, failed
    article_id INTEGER,
    url TEXT,
    progress INTEGER DEFAULT 0, -- 0-100
    error_message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (article_id) REFERENCES articles(id) ON DELETE SET NULL
);

CREATE INDEX idx_user_id ON tasks(user_id);
CREATE INDEX idx_status ON tasks(status);
```

## 核心功能实现

### 1. 用户隔离

所有数据访问都基于 `user_id` 进行过滤：
```go
// 示例：获取用户文章列表
func (r *ArticleRepository) GetByUserID(userID uint, page, pageSize int) ([]Article, error) {
    var articles []Article
    err := r.db.Where("user_id = ?", userID).
        Offset((page - 1) * pageSize).
        Limit(pageSize).
        Order("created_at DESC").
        Find(&articles).Error
    return articles, err
}
```

文件存储路径：
```
data/
  ├── user1/
  │   ├── folder1/
  │   └── folder2/
  └── user2/
      └── folder1/
```

### 2. 下载任务管理

#### 任务状态流转
```
pending → running → completed
              ↓
           failed
```

#### 任务队列实现
```go
type TaskQueue struct {
    tasks chan *Task
    workers int
}

func (q *TaskQueue) AddTask(task *Task) {
    q.tasks <- task
}

func (q *TaskQueue) Start() {
    for i := 0; i < q.workers; i++ {
        go q.worker()
    }
}
```

### 3. 实时进度推送

使用WebSocket推送下载进度：
```go
type Hub struct {
    clients map[*Client]bool
    broadcast chan []byte
    register chan *Client
    unregister chan *Client
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client] = true
        case message := <-h.broadcast:
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
        }
    }
}
```

### 4. 优化的下载机制

#### 重试机制
- 网络错误：自动重试3次
- 超时：可配置超时时间
- 断点续传：支持大文件断点续传

#### 并发控制
- HTML下载：可配置并发数（默认10）
- 资源下载：可配置并发数（默认20）
- 使用信号量控制并发

#### 错误处理
- 记录详细错误日志
- 失败任务可手动重试
- 支持批量重试

### 5. PDF转换优化

- 异步转换，不阻塞下载
- 转换失败不影响HTML保存
- 支持转换队列
- 转换进度实时推送

## 开发规范

### Go代码规范
1. 遵循Go官方代码规范
2. 使用gofmt格式化
3. 使用golangci-lint检查
4. 函数注释使用godoc格式
5. 错误处理：使用errors.Wrap包装

### 前端代码规范
1. 使用TypeScript，避免any类型
2. 组件使用函数式组件 + Hooks
3. 使用ESLint + Prettier
4. 组件命名：PascalCase
5. 文件命名：kebab-case

### Git提交规范
```
feat: 新功能
fix: 修复bug
docs: 文档更新
style: 代码格式调整
refactor: 重构
test: 测试
chore: 构建/工具链
```

## 部署指南

### Docker部署

```yaml
# docker-compose.yml
version: '3.8'
services:
  wxdown:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data
      - ./config.yaml:/app/config.yaml
    environment:
      - GIN_MODE=release
```

### Nginx配置

```nginx
server {
    listen 80;
    server_name wxdown.example.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        
        # WebSocket支持
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

## 复用旧版代码

以下模块可以从旧版复用（需要适配）：
- `pkg/downloader/`：下载器逻辑
- `pkg/parser/`：HTML解析逻辑
- `pkg/converter/`：格式转换逻辑
- `pkg/utils/`：工具函数

复用原则：
1. 保持接口一致性
2. 适配新的错误处理
3. 适配用户隔离机制
4. 添加单元测试

## 开发工作流与常用命令（概要）

本节是给开发者的「日常操作速查表」，详细说明请结合本文前面的架构与模块说明一起阅读。

### 后端开发工作流（Go）

1. 在 `internal/model/` 中新增或修改数据模型  
2. 在 `internal/repository/` 中实现对应的仓库方法  
3. 在 `internal/service/` 中实现业务逻辑  
4. 在 `internal/api/handlers/` 中编写 HTTP 处理器  
5. 在 `internal/api/routes/` 中注册路由与中间件（如需要管理员权限，使用 `AdminMiddleware()`）  
6. 补充/更新相应的测试用例（`*_test.go` 或 `tests/`）

**示例：添加用户管理功能（v3.0）**
- 在 `internal/service/user/user_service.go` 中添加 `CreateUser`、`UpdateUser` 等方法
- 在 `internal/api/handlers/user_handler.go` 中实现 HTTP 处理器
- 在 `internal/api/routes/api.go` 中注册路由组，使用 `AdminMiddleware()` 保护

### 前端开发工作流（web）

1. 在 `web/src/pages/` 中创建或修改页面组件  
2. 在 `web/src/api/` 中补充对应的 API 调用函数  
3. 在 `web/src/App.tsx` 中添加路由（如需要管理员权限，使用 `AdminRoute` 组件）  
4. 在 `web/src/components/Layout/index.tsx` 中添加菜单项（如需要，根据用户角色动态显示）  
5. 更新 `web/src/types/index.ts` 中的类型定义

**示例：添加用户管理页面（v3.0）**
- 创建 `web/src/pages/Users/index.tsx` 页面组件
- 创建 `web/src/api/user.ts` API 客户端
- 在 `App.tsx` 中使用 `AdminRoute` 包裹路由
- 在 `Layout` 组件中根据 `user?.role === 'admin'` 动态显示菜单项  
3. 在路由配置中挂载页面（如 `router.tsx` 或顶层路由文件）  
4. 如需状态持久化，在 `web/src/store/` 中增加或扩展 store  
5. 如需实时交互，在 `web/src/hooks/` 中复用或扩展 `useWebSocket` 等 Hook

### 常用后端命令

```bash
# 运行开发服务器
go run cmd/server/main.go

# 构建二进制
go build -o wxdown-server cmd/server/main.go

# 运行测试
go test ./...

# 代码格式化
go fmt ./...

# 静态检查（如已安装 golangci-lint）
golangci-lint run
```

### 常用前端命令（在 web/ 目录下）

```bash
# 安装依赖
npm install

# 开发模式（含 HMR）
npm run dev

# 构建生产包
npm run build

# 预览构建结果
npm run preview

# 代码检查 / Lint
npm run lint
```

## 📚 相关文档

- [架构设计](ARCHITECTURE.md) - 系统架构和核心模块设计
- [项目结构](PROJECT_STRUCTURE.md) - 目录结构和模块职责
- [API文档](API.md) - 完整的API接口文档
- [前端指南](FRONTEND_GUIDE.md) - 前端开发指南
- [代码复用指南](CODE_REUSE.md) - 如何从旧版复用代码
- [项目总结](SUMMARY.md) - 项目概览和文档导航

