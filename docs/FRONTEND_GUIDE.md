# 前端开发指南

> 本文档面向**前端开发者**：提供前端项目结构、技术栈、开发流程和最佳实践指南。

## 📑 目录

1. [项目结构](#项目结构)
2. [技术栈](#技术栈)
3. [开发流程](#开发流程)
4. [核心功能](#核心功能)
5. [页面说明](#页面说明)
6. [API集成](#api集成)
7. [WebSocket使用](#websocket使用)
8. [状态管理](#状态管理)
9. [样式规范](#样式规范)
10. [最佳实践](#最佳实践)
11. [部署](#部署)
12. [常见问题](#常见问题)

## 项目结构

```
web/
├── public/              # 静态资源
├── src/
│   ├── api/            # API客户端
│   │   ├── client.ts   # Axios实例和拦截器
│   │   ├── auth.ts     # 认证API
│   │   ├── article.ts  # 文章API
│   │   └── task.ts     # 任务API
│   ├── components/      # 组件
│   │   └── Layout/     # 布局组件
│   ├── hooks/          # 自定义Hooks
│   │   └── useWebSocket.ts  # WebSocket Hook
│   ├── pages/          # 页面
│   │   ├── Login/      # 登录页
│   │   ├── Dashboard/  # 仪表盘
│   │   ├── Articles/    # 文章管理
│   │   ├── Download/    # 下载页面
│   │   └── Tasks/       # 任务列表
│   ├── store/          # 状态管理
│   │   └── authStore.ts # 认证状态
│   ├── types/          # TypeScript类型
│   │   └── index.ts
│   ├── App.tsx         # 根组件
│   ├── main.tsx        # 入口文件
│   └── index.css       # 全局样式
├── package.json
├── vite.config.ts
└── tsconfig.json
```

## 技术栈

- **React 18** - UI框架
- **TypeScript** - 类型安全
- **Vite** - 构建工具
- **Ant Design 5.x** - UI组件库
- **React Router** - 路由管理
- **Zustand** - 状态管理
- **React Query** - 数据获取和缓存
- **Axios** - HTTP客户端

## 开发流程

### 1. 安装依赖

```bash
cd web
npm install
```

### 2. 启动开发服务器

```bash
npm run dev
```

访问 http://localhost:5173

### 3. 构建生产版本

```bash
npm run build
```

构建产物在 `dist/` 目录

## 核心功能

### 认证流程

1. 用户在登录页输入用户名和密码
2. 调用 `/api/v1/auth/login` 接口
3. 保存token到localStorage和Zustand store
4. 跳转到仪表盘
5. 后续请求自动携带token

### WebSocket连接

1. 用户登录后自动建立WebSocket连接
2. 连接地址：`ws://localhost:8080/ws?token={token}`
3. 接收任务进度更新消息
4. 自动重连机制

### 数据获取

使用React Query进行数据获取：
- 自动缓存
- 自动刷新
- 乐观更新
- 错误重试

## 页面说明

### 登录页面 (`/login`)
- 用户名密码登录
- 表单验证
- 错误提示

### 仪表盘 (`/`)
- 文章总数
- 任务统计
- 快速概览

### 文章管理 (`/articles`)
- 文章列表（分页）
- 搜索和筛选
- 删除文章
- PDF/Word转换

### 下载页面 (`/download`)
- 单个文章下载
- 批量下载
- 实时进度通知

### 任务列表 (`/tasks`)
- 任务列表（分页）
- 状态筛选
- 进度显示
- 实时更新

### 用户管理 (`/users`) - 仅管理员可见
- 用户列表（分页、搜索）
- 创建用户
- 编辑用户信息
- 重置密码
- 删除用户

## API集成

### 认证API
```typescript
import { authApi } from '@/api/auth'

// 登录
await authApi.login({ username, password })

// 获取用户信息
await authApi.getUserInfo()
```

### 文章API
```typescript
import { articleApi } from '@/api/article'

// 获取文章列表
await articleApi.getArticles({ page: 1, page_size: 20 })

// 下载文章
await articleApi.downloadArticle({ url, folder })
```

### 任务API
```typescript
import { taskApi } from '@/api/task'

// 获取任务列表
await taskApi.getTasks({ page: 1, status: 'running' })
```

### 用户管理API（管理员）
```typescript
import { userApi } from '@/api/user'

// 获取用户列表
await userApi.getUsers({ page: 1, page_size: 20 })

// 创建用户
await userApi.createUser({ username, password, email, role: 'user' })

// 更新用户
await userApi.updateUser(userId, { email, role: 'admin' })

// 重置密码
await userApi.resetPassword(userId, { password: 'newpass' })

// 删除用户
await userApi.deleteUser(userId)
```

## WebSocket使用

```typescript
import { useWebSocket } from '@/hooks/useWebSocket'

function MyComponent() {
  useWebSocket((message) => {
    if (message.type === 'task_progress') {
      console.log('任务进度:', message.data.progress)
    }
  })
}
```

## 状态管理

### 认证状态
```typescript
import { useAuthStore } from '@/store/authStore'

const { user, isAuthenticated, setAuth, clearAuth } = useAuthStore()
```

## 样式规范

- 使用Ant Design组件样式
- 自定义样式使用CSS模块或内联样式
- 响应式设计使用Ant Design的Grid系统

## 最佳实践

1. **组件拆分**：保持组件小而专注
2. **类型安全**：充分利用TypeScript
3. **错误处理**：所有API调用都要处理错误
4. **加载状态**：显示加载和错误状态
5. **用户体验**：提供清晰的反馈

## 部署

### 开发环境
```bash
npm run dev
```

### 生产环境
```bash
npm run build
# 将 dist/ 目录部署到静态文件服务器
```

### Nginx配置
```nginx
server {
    listen 80;
    server_name wxdown.example.com;
    
    root /path/to/web/dist;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    location /api {
        proxy_pass http://localhost:8080;
    }
    
    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

## 常见问题

### Q: WebSocket连接失败？
A: 检查后端服务是否启动，token是否有效

### Q: API请求401错误？
A: token可能已过期，需要重新登录

### Q: 页面刷新后状态丢失？
A: 认证状态已持久化到localStorage，应该不会丢失

### Q: 构建失败？
A: 检查TypeScript类型错误，运行 `npm run lint`

## 📚 相关文档

- [API文档](API.md) - API接口文档和集成示例
- [开发文档](DEVELOPMENT.md) - 后端开发文档
- [项目结构](PROJECT_STRUCTURE.md) - 前端目录结构说明
- [项目总结](SUMMARY.md) - 项目概览和文档导航

