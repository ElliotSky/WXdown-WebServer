# API 文档

> 本文档面向**API使用者**：提供完整的RESTful API接口文档，包括请求格式、响应格式和错误码说明。

## 📑 目录

1. [基础信息](#基础信息)
2. [认证](#认证)
3. [文章管理](#文章管理)
4. [任务管理](#任务管理)
5. [文件管理](#文件管理)
6. [用户管理](#用户管理管理员)
7. [WebSocket](#websocket)
8. [错误码](#错误码)

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **认证方式**: JWT Bearer Token
- **Content-Type**: `application/json`

## 认证

### 登录
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "string",
  "password": "string"
}
```

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "refresh_token_string",
    "expires_in": 3600
  }
}
```

### 刷新Token
```http
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "string"
}
```

### 获取用户信息
```http
GET /api/v1/auth/userinfo
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "id": 1,
    "username": "user1",
    "email": "user@example.com",
    "role": "user"
  }
}
```

## 文章管理

### 下载单个文章
```http
POST /api/v1/articles/download
Authorization: Bearer {token}
Content-Type: application/json

{
  "url": "https://mp.weixin.qq.com/s/xxx",
  "folder": "folder_name (可选)"
}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "task_id": "task_uuid"
  }
}
```

### 批量下载
```http
POST /api/v1/articles/batch-download
Authorization: Bearer {token}
Content-Type: application/json

{
  "urls": [
    "https://mp.weixin.qq.com/s/xxx1",
    "https://mp.weixin.qq.com/s/xxx2"
  ],
  "folder": "folder_name (可选)"
}
```

### 获取文章列表
```http
GET /api/v1/articles?page=1&page_size=20&folder=folder_name&keyword=keyword
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "list": [
      {
        "id": 1,
        "title": "文章标题",
        "author": "作者",
        "publish_time": "2024-01-01T00:00:00Z",
        "original_url": "https://mp.weixin.qq.com/s/xxx",
        "local_path": "/user1/folder/article.html",
        "folder": "folder_name",
        "file_size": 102400,
        "has_pdf": true,
        "has_word": false,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 20
  }
}
```

### 获取文章详情
```http
GET /api/v1/articles/:id
Authorization: Bearer {token}
```

### 删除文章
```http
DELETE /api/v1/articles/:id
Authorization: Bearer {token}
```

## 任务管理

### 获取任务列表
```http
GET /api/v1/tasks?status=running&page=1&page_size=20
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "list": [
      {
        "id": 1,
        "task_type": "download",
        "status": "running",
        "article_id": 1,
        "url": "https://mp.weixin.qq.com/s/xxx",
        "progress": 50,
        "error_message": null,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 20
  }
}
```

### 获取任务详情
```http
GET /api/v1/tasks/:id
Authorization: Bearer {token}
```

### 取消任务
```http
DELETE /api/v1/tasks/:id
Authorization: Bearer {token}
```

## 文件管理

### 获取文件列表
```http
GET /api/v1/files?path=folder_name
Authorization: Bearer {token}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "files": [
      {
        "name": "article.html",
        "path": "folder/article.html",
        "type": "file",
        "size": 102400,
        "modified_at": "2024-01-01T00:00:00Z"
      },
      {
        "name": "subfolder",
        "path": "folder/subfolder",
        "type": "directory",
        "size": 0,
        "modified_at": "2024-01-01T00:00:00Z"
      }
    ]
  }
}
```

### 删除文件/文件夹
```http
DELETE /api/v1/files?path=folder/article.html
Authorization: Bearer {token}
```

## 用户管理（管理员）

> ⚠️ **注意**：以下接口需要管理员权限（role: admin）

### 获取用户列表
```http
GET /api/v1/users?page=1&page_size=20&keyword=
Authorization: Bearer {admin_token}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "list": [
      {
        "id": 1,
        "username": "user1",
        "email": "user1@example.com",
        "role": "user",
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 20
  }
}
```

### 创建用户
```http
POST /api/v1/users
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "username": "newuser",
  "password": "password123",
  "email": "newuser@example.com",
  "role": "user"
}
```

**响应**:
```json
{
  "code": 200,
  "data": {
    "id": 2,
    "username": "newuser",
    "email": "newuser@example.com",
    "role": "user"
  }
}
```

### 更新用户
```http
PUT /api/v1/users/:id
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "email": "updated@example.com",
  "role": "admin"
}
```

### 重置密码
```http
POST /api/v1/users/:id/reset-password
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "password": "newpassword123"
}
```

### 删除用户
```http
DELETE /api/v1/users/:id
Authorization: Bearer {admin_token}
```

**注意**：不能删除自己的账号

## WebSocket

### 连接
```http
WS /ws?token={jwt_token}
```

### 消息格式

#### 任务进度更新
```json
{
  "type": "task_progress",
  "data": {
    "task_id": "task_uuid",
    "progress": 50,
    "status": "running"
  }
}
```

#### 任务完成
```json
{
  "type": "task_completed",
  "data": {
    "task_id": "task_uuid",
    "article_id": 1
  }
}
```

#### 任务失败
```json
{
  "type": "task_failed",
  "data": {
    "task_id": "task_uuid",
    "error_message": "下载失败：网络错误"
  }
}
```

## 错误码

| 错误码 | 说明 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 403 | 禁止访问 |
| 404 | 资源不存在 |
| 500 | 服务器内部错误 |

## 错误响应格式

```json
{
  "code": 400,
  "message": "请求参数错误",
  "data": null
}
```

## 📚 相关文档

- [开发文档](DEVELOPMENT.md) - 技术架构和API设计
- [前端指南](FRONTEND_GUIDE.md) - 前端API集成示例
- [架构设计](ARCHITECTURE.md) - 系统架构设计
- [项目总结](SUMMARY.md) - 项目概览和文档导航

