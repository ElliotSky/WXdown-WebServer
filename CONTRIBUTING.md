# 贡献指南

感谢您对 WXdown-Webserver v3.0 项目的关注！我们欢迎所有形式的贡献。

## 项目背景

本项目是基于 [WXdown](https://github.com/systemmin/wxdown) 进行完全重构开发的。我们仅复用了原项目的文章解析与下载逻辑，其余部分均为全新开发。感谢原项目作者 [systemmin](https://github.com/systemmin) 的开源贡献。

## 如何贡献

### 报告 Bug

如果您发现了 bug，请：

1. 检查 [Issues](https://github.com/your-username/wxdown-webserver/issues) 中是否已有相关问题
2. 如果没有，请创建一个新的 Issue，使用 [Bug 报告模板](.github/ISSUE_TEMPLATE/bug_report.md)
3. 提供尽可能详细的信息，包括：
   - 操作系统和版本
   - Go 和 Node.js 版本
   - 重现步骤
   - 错误日志

### 提出新功能

如果您有功能建议：

1. 检查 [Issues](https://github.com/your-username/wxdown-webserver/issues) 中是否已有相关讨论
2. 如果没有，请创建一个新的 Issue，使用 [功能请求模板](.github/ISSUE_TEMPLATE/feature_request.md)
3. 详细描述功能需求和使用场景

### 提交代码

#### 1. Fork 项目

点击 GitHub 上的 "Fork" 按钮，将项目 fork 到您的账户。

#### 2. 克隆您的 Fork

```bash
git clone https://github.com/your-username/wxdown-webserver.git
cd wxdown-webserver
```

#### 3. 添加上游仓库

```bash
git remote add upstream https://github.com/original-owner/wxdown-webserver.git
```

#### 4. 创建分支

```bash
git checkout -b feature/your-feature-name
# 或
git checkout -b fix/your-bug-fix
```

#### 5. 进行更改

- 编写代码
- 添加测试
- 更新文档
- 确保代码通过 lint 检查

#### 6. 提交更改

```bash
git add .
git commit -m "feat: 添加新功能描述"
```

**提交信息规范：**

- `feat:` - 新功能
- `fix:` - Bug 修复
- `docs:` - 文档更新
- `style:` - 代码格式调整（不影响代码运行）
- `refactor:` - 代码重构
- `perf:` - 性能优化
- `test:` - 测试相关
- `chore:` - 构建/工具相关

#### 7. 推送更改

```bash
git push origin feature/your-feature-name
```

#### 8. 创建 Pull Request

1. 访问您的 GitHub Fork
2. 点击 "New Pull Request"
3. 选择您的分支
4. 填写 PR 描述，使用 [PR 模板](.github/PULL_REQUEST_TEMPLATE.md)
5. 提交 PR

## 代码规范

### Go 代码

- 遵循 [Effective Go](https://go.dev/doc/effective_go) 规范
- 使用 `gofmt` 格式化代码
- 运行 `golangci-lint` 检查代码质量
- 添加必要的注释和文档

### 前端代码

- 遵循 TypeScript 最佳实践
- 使用 ESLint 检查代码
- 保持组件简洁和可复用
- 添加必要的类型定义

### 提交前检查

```bash
# Go 代码检查
go fmt ./...
go vet ./...
go test ./...

# 前端代码检查
cd web
npm run lint
```

## 开发环境设置

请参考 [开发文档](docs/DEVELOPMENT.md) 了解详细的开发环境设置步骤。

## 测试

### 运行测试

```bash
# Go 测试
go test ./...

# 前端测试（如果有）
cd web
npm test
```

### 编写测试

- 为新功能添加单元测试
- 确保测试覆盖率不降低
- 测试应该清晰、独立、可重复

## 文档

- 更新相关文档
- 添加代码注释
- 更新 README（如需要）
- 添加使用示例

## 行为准则

- 尊重所有贡献者
- 接受建设性批评
- 专注于对项目最有利的事情
- 对其他社区成员表示同理心

## 问题？

如果您有任何问题，请：

1. 查看 [文档](docs/)
2. 搜索 [Issues](https://github.com/your-username/wxdown-webserver/issues)
3. 创建新的 Issue 提问

感谢您的贡献！🎉

