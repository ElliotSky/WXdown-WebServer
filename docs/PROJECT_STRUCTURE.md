# 项目结构说明

> 本文是 **项目目录与模块职责的权威说明**：如果需要了解「代码放在哪、每个目录负责什么」，以此文为准；`README.md` 和其他文档只给出简化视图。

本文档详细说明项目的目录结构和各模块职责。

## 目录树

```
WXdown-Webserver/
├── cmd/                          # 应用程序入口
│   └── server/
│       └── main.go              # 主程序入口，初始化并启动服务
│
├── internal/                     # 内部私有代码（不对外暴露）
│   ├── api/                     # API层
│   │   ├── handlers/            # HTTP请求处理器
│   │   │   ├── auth_handler.go  # 认证相关处理器
│   │   │   ├── user_handler.go  # 用户管理处理器（管理员）
│   │   │   ├── article_handler.go # 文章相关处理器
│   │   │   ├── download_handler.go # 下载相关处理器
│   │   │   ├── task_handler.go  # 任务相关处理器
│   │   │   ├── convert_handler.go # 格式转换处理器
│   │   │   └── validation.go    # 请求验证辅助函数
│   │   ├── middleware/          # 中间件
│   │   │   ├── auth.go          # JWT认证中间件
│   │   │   ├── admin.go         # 管理员权限检查中间件
│   │   │   ├── cors.go          # CORS处理
│   │   │   ├── logging.go       # 日志记录
│   │   │   └── recovery.go      # 错误恢复
│   │   └── routes/              # 路由定义
│   │       ├── api.go           # API路由
│   │       └── websocket.go     # WebSocket路由
│   │
│   ├── service/                  # 业务逻辑层
│   │   ├── download/            # 下载服务
│   │   │   ├── download_service.go # 下载服务（HTML和资源下载）
│   │   │   └── converter_service.go # 格式转换服务
│   │   ├── user/                # 用户服务
│   │   │   └── user_service.go  # 用户CRUD、认证
│   │   ├── article/             # 文章服务
│   │   │   └── article_service.go # 文章管理
│   │   └── task/                # 任务管理服务
│   │       ├── task_service.go  # 任务CRUD
│   │       └── task_queue.go    # 任务队列
│   │
│   ├── repository/              # 数据访问层
│   │   ├── user.go             # 用户数据访问
│   │   ├── article.go          # 文章数据访问
│   │   └── task.go             # 任务数据访问
│   │
│   ├── model/                   # 数据模型
│   │   ├── user.go             # 用户模型
│   │   ├── article.go          # 文章模型
│   │   └── task.go             # 任务模型
│   │
│   └── websocket/              # WebSocket处理
│       ├── hub.go              # WebSocket Hub
│       └── client.go           # WebSocket客户端
│
├── pkg/                         # 可复用的公共包
│   ├── auth/                    # 认证相关
│   │   ├── jwt.go              # JWT生成和验证
│   │   └── password.go         # 密码加密
│   ├── downloader/              # 下载器（可复用旧版）
│   │   ├── http_client.go      # HTTP客户端
│   │   └── file_downloader.go  # 文件下载
│   ├── parser/                  # HTML解析器（可复用旧版）
│   │   └── html_parser.go      # HTML解析
│   ├── converter/               # 格式转换器（可复用旧版）
│   │   ├── pdf.go              # PDF转换
│   │   └── word.go             # Word转换
│   ├── utils/                   # 工具函数（可复用旧版）
│   │   ├── file.go             # 文件操作
│   │   ├── url.go              # URL处理
│   │   ├── time.go             # 时间工具
│   │   └── string.go           # 字符串处理
│   └── logger/                  # 日志
│       └── logger.go           # 日志封装
│
├── web/                         # 前端代码
│   ├── public/                 # 静态资源
│   │   ├── favicon.ico
│   │   └── ...
│   ├── src/
│   │   ├── components/         # React组件
│   │   │   └── Layout/         # 布局组件
│   │   ├── pages/              # 页面
│   │   │   ├── Login.tsx       # 登录页
│   │   │   ├── Dashboard.tsx   # 仪表盘
│   │   │   ├── Articles.tsx    # 文章列表
│   │   │   ├── Download.tsx    # 下载页
│   │   │   ├── Tasks.tsx        # 任务列表
│   │   │   └── Users.tsx        # 用户管理（管理员）
│   │   ├── hooks/              # 自定义Hooks
│   │   │   └── useWebSocket.ts # WebSocket Hook
│   │   ├── contexts/           # React Context
│   │   │   └── WebSocketContext.tsx # WebSocket上下文
│   │   ├── store/              # 状态管理
│   │   │   └── authStore.ts   # 认证状态（Zustand）
│   │   ├── api/               # API客户端
│   │   │   ├── client.ts      # HTTP客户端
│   │   │   ├── auth.ts        # 认证API
│   │   │   ├── user.ts        # 用户管理API（管理员）
│   │   │   ├── article.ts     # 文章API
│   │   │   └── task.ts        # 任务API
│   │   ├── utils/             # 工具函数（如有需要）
│   │   ├── types/             # TypeScript类型
│   │   │   └── index.ts       # 所有类型定义（User, Article, Task等）
│   │   ├── App.tsx            # 根组件（包含路由配置）
│   │   └── main.tsx           # 入口文件
│   ├── package.json
│   ├── vite.config.ts
│   └── tsconfig.json
│
├── config/                     # 配置文件
│   ├── config.yaml.example    # 配置示例
│   └── config.go               # 配置加载
│
├── migrations/                 # 数据库迁移
│   ├── 001_init.sql           # 初始化表结构
│   └── ...
│
├── scripts/                    # 脚本文件
│   ├── build.sh               # 构建脚本
│   ├── deploy.sh              # 部署脚本
│   └── migrate.sh             # 迁移脚本
│
├── docker/                     # Docker相关
│   ├── Dockerfile             # Docker镜像构建
│   └── docker-compose.yml     # Docker Compose配置
│
├── docs/                       # 文档
│   ├── DEVELOPMENT.md         # 开发文档
│   ├── API.md                 # API文档
│   ├── DEPLOYMENT.md          # 部署文档
│   ├── ARCHITECTURE.md        # 架构设计
│   ├── CODE_REUSE.md          # 代码复用指南
│   ├── FRONTEND_GUIDE.md      # 前端开发指南
│   ├── PROJECT_COMPLETE.md    # 项目完成总结
│   ├── SUMMARY.md             # 项目总结
│   └── PROJECT_STRUCTURE.md   # 项目结构说明（本文件）
│
├── tests/                      # 测试代码
│   ├── unit/                  # 单元测试
│   └── integration/           # 集成测试
│
├── go.mod                      # Go模块定义
├── go.sum                      # Go依赖校验
├── .gitignore                  # Git忽略文件
└── README.md                   # 项目说明
```

## 模块职责说明

### cmd/server/
**职责**：应用程序入口
- 加载配置
- 初始化数据库
- 注册路由和中间件
- 启动HTTP和WebSocket服务
- 优雅关闭

### internal/api/
**职责**：HTTP API层
- **handlers/**：处理HTTP请求，调用service层
- **middleware/**：请求中间件（认证、日志、CORS等）
- **routes/**：路由定义和注册

### internal/service/
**职责**：业务逻辑层
- 实现核心业务逻辑
- 调用repository层进行数据操作
- 调用pkg层进行工具操作
- 不直接处理HTTP请求

### internal/repository/
**职责**：数据访问层
- 封装数据库操作
- 实现CRUD操作
- 数据查询和过滤
- 用户数据隔离

### internal/model/
**职责**：数据模型定义
- 定义数据库表结构
- GORM模型定义
- 数据验证规则

### pkg/
**职责**：可复用的公共包
- 可以被其他项目导入
- 不依赖internal包
- 保持接口稳定

### web/
**职责**：前端应用
- React + TypeScript
- 现代化UI设计
- 实时通信（WebSocket）
- 状态管理

## 代码组织原则

### 1. 分层架构
```
API Layer (handlers)
    ↓
Service Layer (business logic)
    ↓
Repository Layer (data access)
    ↓
Database
```

### 2. 依赖方向
- 上层依赖下层
- 下层不依赖上层
- 同层之间避免循环依赖

### 3. 模块划分
- 按功能模块划分（user, article, task等）
- 每个模块包含完整的CRUD
- 模块之间通过接口交互

### 4. 代码复用
- 公共逻辑放在pkg包
- 业务逻辑放在service层
- 避免代码重复

## 命名规范

### Go代码
- 包名：小写，单数形式
- 文件名：snake_case
- 类型名：PascalCase
- 函数名：PascalCase（公开），camelCase（私有）
- 常量：PascalCase

### 前端代码
- 组件名：PascalCase
- 文件名：PascalCase（组件），camelCase（工具）
- 变量名：camelCase
- 常量：UPPER_SNAKE_CASE

## 文件大小建议

- 单个文件不超过500行
- 超过时考虑拆分
- 保持单一职责原则

## 测试文件位置

- 单元测试：与被测试文件同目录，`*_test.go`
- 集成测试：`tests/integration/`
- E2E测试：`tests/e2e/`

## 📚 相关文档

- [开发文档](DEVELOPMENT.md) - 技术架构和开发指南
- [架构设计](ARCHITECTURE.md) - 系统架构和模块设计
- [项目总结](SUMMARY.md) - 项目概览和文档导航
- [项目完成总结](PROJECT_COMPLETE.md) - 项目完成情况

