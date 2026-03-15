# 代码复用指南

> 本文档面向**需要从旧版迁移代码的开发者**：说明如何从原版 [WXdown](https://github.com/systemmin/wxdown) 复用代码到新版本，包括适配要点和注意事项。

## 项目背景

本项目基于 [WXdown](https://github.com/systemmin/wxdown) 进行完全重构开发，仅复用了原项目的文章解析与下载逻辑。感谢原项目作者 [systemmin](https://github.com/systemmin) 的开源贡献。

## 📑 目录

1. [可复用的模块](#可复用的模块)
2. [复用步骤](#复用步骤)
3. [具体模块适配示例](#具体模块适配示例)
4. [测试复用代码](#测试复用代码)
5. [注意事项](#注意事项)
6. [复用检查清单](#复用检查清单)

本文档说明如何从旧版WXdown复用代码到新版本。

## 可复用的模块

### 1. 下载器模块 (`pkg/downloader/`)

#### 旧版位置
- `wxdown-src/pkg/down/file.go`
- `wxdown-src/pkg/utils/http_client.go`

#### 复用内容
- HTTP客户端封装
- 文件下载逻辑
- 重试机制
- 超时处理

#### 适配要点
```go
// 旧版
func DownloadFile(url, savePath string) error

// 新版（需要添加用户隔离）
func DownloadFile(userID uint, url, savePath string) error
```

### 2. HTML解析器 (`pkg/parser/`)

#### 旧版位置
- `wxdown-src/internal/service/save_html.go`
- `wxdown-src/internal/service/html_parallel.go`

#### 复用内容
- HTML解析逻辑（goquery）
- 资源提取（图片、音频、视频）
- HTML清理和优化

#### 适配要点
```go
// 旧版
func ParseHTML(html string) (*Article, []Resource)

// 新版（保持接口，内部适配）
func ParseHTML(html string) (*Article, []Resource)
```

### 3. 格式转换器 (`pkg/converter/`)

#### 旧版位置
- `wxdown-src/internal/service/html_parallel.go` (fileFormatConversion)

#### 复用内容
- PDF转换逻辑（wkhtmltopdf）
- Word转换逻辑（pandoc）
- 转换选项配置

#### 适配要点
```go
// 旧版
func ConvertToPDF(htmlPath, pdfPath string) error

// 新版（添加用户上下文）
func ConvertToPDF(userID uint, htmlPath, pdfPath string) error
```

### 4. 工具函数 (`pkg/utils/`)

#### 旧版位置
- `wxdown-src/pkg/utils/*.go`

#### 复用内容
- URL处理
- 文件操作
- 时间工具
- 字符串处理

#### 适配要点
- 大部分工具函数可以直接复用
- 需要添加用户路径相关的工具函数

## 复用步骤

### 步骤1：复制文件

```bash
# 创建目标目录
mkdir -p pkg/{downloader,parser,converter,utils}

# 复制文件（示例）
cp ../WXdown/wxdown-src/pkg/down/file.go pkg/downloader/
cp ../WXdown/wxdown-src/pkg/utils/http_client.go pkg/downloader/
```

### 步骤2：修改包名

```go
// 旧版
package down

// 新版
package downloader
```

### 步骤3：适配接口

#### 添加用户上下文
```go
// 旧版
type Downloader struct {
    client *http.Client
}

// 新版
type Downloader struct {
    client *http.Client
    userID uint  // 新增
}
```

#### 适配路径处理
```go
// 旧版
func (d *Downloader) Download(url, savePath string) error {
    // savePath: /data/folder/article.html
}

// 新版
func (d *Downloader) Download(url, savePath string) error {
    // savePath: /data/{username}/folder/article.html
    // 需要确保路径包含用户名
}
```

### 步骤4：错误处理统一

```go
// 旧版
if err != nil {
    log.Println(err)
    return err
}

// 新版（使用结构化错误）
if err != nil {
    return fmt.Errorf("download failed: %w", err)
}
```

### 步骤5：添加单元测试

```go
func TestDownloader_Download(t *testing.T) {
    d := NewDownloader(1) // userID = 1
    err := d.Download("https://example.com", "/tmp/test.html")
    assert.NoError(t, err)
}
```

## 具体模块适配示例

### 下载器适配

```go
// pkg/downloader/downloader.go
package downloader

import (
    "context"
    "fmt"
    "net/http"
    "time"
)

type Downloader struct {
    client *http.Client
    userID uint
    timeout time.Duration
}

func NewDownloader(userID uint, timeout time.Duration) *Downloader {
    return &Downloader{
        client: &http.Client{
            Timeout: timeout,
        },
        userID: userID,
        timeout: timeout,
    }
}

func (d *Downloader) Download(ctx context.Context, url, savePath string) error {
    // 复用旧版的下载逻辑
    // 但需要确保savePath包含用户目录
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return fmt.Errorf("create request: %w", err)
    }
    
    // 设置User-Agent等（复用旧版逻辑）
    req.Header.Set("User-Agent", "Mozilla/5.0...")
    
    resp, err := d.client.Do(req)
    if err != nil {
        return fmt.Errorf("download failed: %w", err)
    }
    defer resp.Body.Close()
    
    // 保存文件（复用旧版逻辑）
    // ...
    
    return nil
}
```

### HTML解析器适配

```go
// pkg/parser/parser.go
package parser

import (
    "github.com/PuerkitoBio/goquery"
)

type Article struct {
    Title       string
    Author      string
    PublishTime time.Time
    Content     string
    Resources   []Resource
}

type Resource struct {
    Type string // image, audio, video
    URL  string
    LocalPath string
}

func ParseHTML(html string) (*Article, []Resource, error) {
    // 复用旧版的goquery解析逻辑
    doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
    if err != nil {
        return nil, nil, fmt.Errorf("parse html: %w", err)
    }
    
    // 提取标题、作者等（复用旧版逻辑）
    title := doc.Find("h1").Text()
    
    // 提取资源（复用旧版逻辑）
    var resources []Resource
    doc.Find("img").Each(func(i int, s *goquery.Selection) {
        src, _ := s.Attr("src")
        resources = append(resources, Resource{
            Type: "image",
            URL:  src,
        })
    })
    
    return &Article{
        Title: title,
        Resources: resources,
    }, resources, nil
}
```

## 测试复用代码

### 单元测试

```go
// pkg/downloader/downloader_test.go
func TestDownloader_Download(t *testing.T) {
    d := NewDownloader(1, 30*time.Second)
    
    // 使用测试服务器
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("test content"))
    }))
    defer server.Close()
    
    err := d.Download(context.Background(), server.URL, "/tmp/test.html")
    assert.NoError(t, err)
}
```

### 集成测试

```go
// tests/integration/download_test.go
func TestDownloadIntegration(t *testing.T) {
    // 测试完整的下载流程
    // 包括HTML解析、资源下载等
}
```

## 注意事项

1. **保持向后兼容**：尽量保持接口一致，减少改动
2. **添加用户隔离**：所有文件操作都要考虑用户隔离
3. **错误处理**：统一错误处理格式
4. **日志记录**：添加结构化日志
5. **性能优化**：复用时要考虑性能影响
6. **测试覆盖**：复用代码要有充分的测试

## 复用检查清单

- [ ] 复制文件到新项目
- [ ] 修改包名
- [ ] 适配用户隔离
- [ ] 统一错误处理
- [ ] 添加单元测试
- [ ] 更新文档
- [ ] 性能测试
- [ ] 代码审查

## 📚 相关文档

- [开发文档](DEVELOPMENT.md) - 技术架构和开发指南
- [项目结构](PROJECT_STRUCTURE.md) - 项目目录结构
- [项目总结](SUMMARY.md) - 项目概览和文档导航
- [项目完成总结](PROJECT_COMPLETE.md) - 项目完成情况

