# GitHub 配置文件说明

本目录包含 GitHub 相关的配置文件。

## 文件说明

### 工作流 (Workflows)

- **`.github/workflows/ci.yml`**: CI/CD 工作流
  - 运行测试
  - 代码检查（golangci-lint）
  - 多平台构建
  - Docker 镜像构建和推送

- **`.github/workflows/release.yml`**: 发布工作流
  - 当创建 v3.* 标签时自动触发
  - 构建多平台二进制文件
  - 创建 GitHub Release

### Issue 和 PR 模板

- **`.github/ISSUE_TEMPLATE/bug_report.md`**: Bug 报告模板
- **`.github/ISSUE_TEMPLATE/feature_request.md`**: 功能请求模板
- **`.github/PULL_REQUEST_TEMPLATE.md`**: Pull Request 模板

### 其他配置

- **`.github/dependabot.yml`**: Dependabot 配置
  - 自动更新 Go 依赖
  - 自动更新 npm 依赖
  - 自动更新 GitHub Actions

- **`.github/FUNDING.yml`**: 资助配置（可选）

## 使用说明

### 设置 GitHub Actions Secrets

如果使用 Docker Hub 推送镜像，需要设置以下 Secrets：

1. 进入仓库 Settings > Secrets and variables > Actions
2. 添加以下 Secrets：
   - `DOCKER_USERNAME`: Docker Hub 用户名
   - `DOCKER_PASSWORD`: Docker Hub 密码或访问令牌

### 触发 Release

创建并推送标签以触发发布：

```bash
git tag v3.0.0
git push origin v3.0.0
```

### 手动触发工作流

1. 进入 Actions 标签页
2. 选择对应的工作流
3. 点击 "Run workflow"

