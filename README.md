# WXdown-Webserver v3.9

<div align="center">

**现代化的微信公众号文章离线保存系统**

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![React](https://img.shields.io/badge/React-18-61DAFB?style=flat&logo=react)](https://reactjs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.0+-3178C6?style=flat&logo=typescript)](https://www.typescriptlang.org/)
[![License](https://img.shields.io/badge/License-Apache--2.0-green.svg)](https://opensource.org/licenses/Apache-2.0)

[快速开始](#-快速开始) • [文档](#-文档) • [特性](#-核心特性) • [贡献](#-贡献)

</div>

---

## 📖 项目简介

WXdown-Webserver v3.9 是基于 [WXdown](https://github.com/systemmin/wxdown) 进行完全重构开发的现代化微信公众号文章离线保存系统。本项目仅复用了原项目的文章解析与下载逻辑，其余部分均为全新开发。采用 Go + React 技术栈，提供多用户支持、实时下载进度、格式转换等完整功能。

### ✨ 核心特性

#### 保留的原有优秀特点
- ✅ **完整保存**：保存公众号文章至本地（HTML格式）
- ✅ **格式转换**：支持HTML转PDF（wkhtmltopdf）和Word（pandoc）
- ✅ **资源下载**：图片、音频、视频资源完整下载
- ✅ **合集支持**：支持首页合集、标签合集保存
- ✅ **高性能**：轻量级、高并发设计

#### 🆕 新增功能
- 🆕 **多用户系统**：用户数据完全隔离，支持多用户同时使用
- 🆕 **现代化前端**：React + TypeScript + Ant Design，响应式设计
- 🆕 **实时进度**：WebSocket实时推送下载进度和任务状态
- 🆕 **任务队列**：智能任务调度，支持批量下载和错误重试
- 🆕 **根路由支持**：便于Nginx反向代理配置，支持子路径部署
- 🆕 **纯web化**：部署即多端

## 🚀 快速开始

### 前置要求

- **Go** 1.22+ (推荐 1.23)
- **Node.js** 18+
- **SQLite3**
- **wkhtmltopdf** (可选，用于PDF转换)
- **pandoc** (可选，用于Word转换)

### 一键启动

```bash
# 1. 克隆项目
git clone <repository-url>
cd WXdown-Webserver

# 2. 准备配置文件
cp config/config.yaml.example config/config.yaml
# 编辑配置文件，至少修改JWT密钥

# 3. 使用启动脚本（推荐）
./start.sh
```

### 手动启动

<details>
<summary>点击展开详细步骤</summary>

#### 1. 准备配置文件

```bash
cp config/config.yaml.example config/config.yaml
# 编辑配置文件，至少修改JWT密钥
```

#### 2. 安装前端依赖

```bash
cd web
npm install
```

#### 3. 启动后端服务

```bash
# 在项目根目录
go run cmd/server/main.go
```

后端将在 `http://localhost:8080` 启动

#### 4. 启动前端服务

```bash
# 在新终端窗口
cd web
npm run dev
```

前端将在 `http://localhost:5173` 启动

#### 5. 访问系统

打开浏览器访问：http://localhost:5173

**默认管理员账号：**
- 用户名：`admin`
- 密码：`admin123`

⚠️ **首次登录后请立即修改密码！**

</details>

📖 更多启动选项和常见问题，请查看 [快速开始指南](QUICK_START.md)

## 🛠️ 技术栈

### 后端
- **语言**: Go 1.23+
- **Web框架**: [Gin](https://gin-gonic.com/) (高性能HTTP框架)
- **数据库**: SQLite (开发) / PostgreSQL (生产可选)
- **ORM**: [GORM](https://gorm.io/)
- **认证**: JWT (JSON Web Token)
- **实时通信**: WebSocket (gorilla/websocket)
- **HTML解析**: [goquery](https://github.com/PuerkitoBio/goquery)

### 前端
- **框架**: React 18 + TypeScript
- **构建工具**: [Vite](https://vitejs.dev/)
- **UI框架**: [Ant Design 5.x](https://ant.design/)
- **状态管理**: [Zustand](https://zustand-demo.pmnd.rs/)
- **数据获取**: [React Query](https://tanstack.com/query)
- **实时通信**: WebSocket Client

## 📁 项目结构

```
WXdown-Webserver/
├── cmd/                        # 应用入口
│   └── server/                # 主服务入口（main.go）
│
├── internal/                   # 内部业务代码（私有）
│   ├── api/                   # API层（handlers / middleware / routes）
│   │   ├── handlers/          # HTTP 请求处理器（auth, user, article, task, download, convert 等）
│   │   ├── middleware/        # 中间件（JWT、权限、日志、CORS、恢复等）
│   │   └── routes/            # 路由注册（REST API + WebSocket）
│   ├── service/               # 业务逻辑层（download / user / article / task 等）
│   ├── repository/            # 数据访问层（User / Article / Task 持久化）
│   ├── model/                 # 数据模型（GORM 模型与校验）
│   └── websocket/             # WebSocket Hub 与客户端管理
│
├── pkg/                        # 可复用公共包（与业务解耦）
│   ├── auth/                  # JWT & 密码加密
│   ├── downloader/            # 通用下载器
│   ├── parser/                # HTML 解析器
│   ├── converter/             # PDF / Word 转换
│   ├── utils/                 # 工具函数（文件、URL、时间、字符串等）
│   └── logger/                # 日志封装
│
├── web/                        # 前端应用（React + TS + Vite）
│   ├── public/                # 静态资源
│   └── src/
│       ├── api/               # API 客户端（auth / user / article / task 等）
│       ├── components/        # 通用组件 & 布局
│       ├── pages/             # 页面（登录、仪表盘、任务、用户管理等）
│       ├── hooks/             # 自定义 Hooks（如 WebSocket）
│       ├── store/             # 状态管理（Zustand）
│       ├── types/             # TS 类型定义
│       └── utils/             # 前端工具方法
│
├── config/                     # 配置文件（config.yaml 等）
├── migrations/                 # 数据库迁移脚本
├── scripts/                    # 构建 / 部署 / 迁移脚本
├── docker/                     # Docker 与 docker-compose 配置
├── docs/                       # 文档目录（架构 / 开发 / 部署 / API 等）
├── tests/                      # 单元测试与集成测试
└── data/                       # 用户离线数据存储根目录（按用户隔离）
```

📖 详细结构说明请参考 [项目结构文档](docs/PROJECT_STRUCTURE.md)

## 📚 文档

### 快速入门
- [快速开始指南](QUICK_START.md) - 5分钟快速启动项目

### 开发文档
- [开发文档](docs/DEVELOPMENT.md) - 技术架构、API设计、数据库设计、开发工作流
- [架构设计](docs/ARCHITECTURE.md) - 系统架构、核心模块设计、技术选型
- [项目结构](docs/PROJECT_STRUCTURE.md) - 目录结构和模块职责说明
- [API文档](docs/API.md) - 完整的API接口文档
- [前端指南](docs/FRONTEND_GUIDE.md) - 前端开发指南和最佳实践

### 部署文档
- [部署文档](docs/DEPLOYMENT.md) - 开发环境、生产环境、Docker部署指南

### 其他文档
- [代码复用指南](docs/CODE_REUSE.md) - 如何从旧版复用代码
- [代码审查报告](docs/CODE_REVIEW.md) - 代码质量审查结果
- [项目总结](docs/PROJECT_COMPLETE.md) - 项目完成情况和阶段总结

## ⚙️ 配置说明

主要配置项（`config/config.yaml`）：

- `server.port`: 服务端口（默认8080）
- `jwt.secret`: JWT密钥（**生产环境必须修改**）
- `storage.root_path`: 数据存储路径
- `converter.pdf.enable`: 是否启用PDF转换
- `converter.word.enable`: 是否启用Word转换

📖 详细配置说明请参考 [开发文档](docs/DEVELOPMENT.md)

## 🤝 贡献

欢迎贡献代码！请遵循以下规范：

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

### 开发规范

- 遵循项目代码规范（Go: gofmt, 前端: ESLint + Prettier）
- 提交前运行测试
- 更新相关文档
- 使用清晰的 Commit Message（遵循 [Conventional Commits](https://www.conventionalcommits.org/)）

## 🙏 致谢

本项目基于 [WXdown](https://github.com/systemmin/wxdown) 进行完全重构开发。

### 原项目信息
- **项目名称**: [WXdown](https://github.com/systemmin/wxdown)
- **作者**: [systemmin](https://github.com/systemmin)
- **许可证**: Apache-2.0

### 复用内容
本项目仅复用了原项目的以下核心逻辑：
- 微信公众号文章 HTML 解析逻辑
- 文章资源（图片、音频、视频）下载逻辑
- 合集（首页合集、标签合集）解析逻辑

### 重构内容
- ✅ 完全重写的后端架构（多用户系统、任务队列、WebSocket 实时通信）
- ✅ 全新的现代化前端（React + TypeScript + Ant Design）
- ✅ 数据库设计（SQLite/PostgreSQL 支持）
- ✅ API 设计（RESTful API + WebSocket）
- ✅ 用户认证与授权系统
- ✅ 任务管理与进度追踪
- ✅ Docker 容器化部署

感谢原项目作者 [systemmin](https://github.com/systemmin) 的开源贡献，为本项目提供了坚实的基础。

## 📝 许可证

本项目遵循 [Apache-2.0](https://spdx.org/licenses/Apache-2.0.html) 许可证。

本项目基于 [WXdown](https://github.com/systemmin/wxdown) 进行重构开发，原项目同样采用 Apache-2.0 许可证。

## ⚠️ 免责声明

**重要提示**：请确保遵循网站的使用条款和政策。使用本软件造成的任何影响由使用者自行承担。

- 本软件完全免费，仅供学习交流使用
- 请勿传播未经授权的文章或图片
- 严禁用于商业用途，请勿传播下载的数据
- 本脚本所获取的资源完全合法，与浏览器能直接获得的资源一致
- 在保存、转换文章或管理图片时，请注意版权和法律规定

## 📞 联系方式

如有问题或建议，请通过以下方式联系：

- 提交 [Issue](https://github.com/your-repo/issues)
- 提交 [Pull Request](https://github.com/your-repo/pulls)

---

<div align="center">

**如果这个项目对你有帮助，请给个 ⭐ Star！**

Made with ❤️ by Elliot Sky Wan

</div>
