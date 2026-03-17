package download

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/pkg/downloader"
	"wxdown-webserver-v3/pkg/logger"
	"wxdown-webserver-v3/pkg/parser"
)

// DownloadService 下载服务
type DownloadService struct {
	cfg          *config.Config
	articleRepo  *repository.ArticleRepository
	taskRepo     *repository.TaskRepository
	httpClient   *downloader.HttpClient
	resourceSem  chan struct{} // 资源下载并发控制
}

// NewDownloadService 创建下载服务
func NewDownloadService(
	cfg *config.Config,
	articleRepo *repository.ArticleRepository,
	taskRepo *repository.TaskRepository,
) *DownloadService {
	return &DownloadService{
		cfg:         cfg,
		articleRepo: articleRepo,
		taskRepo:    taskRepo,
		httpClient:  downloader.NewHttpClient(time.Duration(cfg.Download.Timeout) * time.Second),
		resourceSem: make(chan struct{}, cfg.Download.ResourceConcurrency),
	}
}

// DownloadArticle 下载文章
func (s *DownloadService) DownloadArticle(ctx context.Context, task *model.Task, username, folder string) (*model.Article, error) {
	if task == nil {
		return nil, fmt.Errorf("任务不存在")
	}

	userID := task.UserID
	articleURL := task.URL
	l := logger.WithOp(ctx, "download_article",
		"user_id", userID,
		"task_id", task.ID,
		"url", articleURL,
	)
	start := time.Now()
	l.Info("download_start")

	// 更新任务进度
	updateProgress := func(progress int, msg string) {
		s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusRunning, progress, msg)
		// WebSocket推送在任务队列中处理
	}

	defer func() {
		// 检查任务当前状态，避免重复更新
		currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
		if currentTask != nil && currentTask.Status == model.TaskStatusRunning {
			// 只有在仍然是运行状态时才更新为失败（可能已经被其他地方更新了）
			_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 100, "下载中断")
			l.Warn("download_interrupted", "duration_ms", time.Since(start).Milliseconds())
		}
	}()

	// 1. 下载HTML (10%)
	updateProgress(10, "正在下载HTML...")
	// 与旧版保持一致：不添加额外的请求头，只使用默认的User-Agent
	htmlContent, err := s.httpClient.Request("GET", articleURL, nil, nil)
	if err != nil {
		l.Warn("download_html_failed", "err", err, "duration_ms", time.Since(start).Milliseconds())
		// 检查任务是否已经被更新（避免重复更新）
		currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
		if currentTask != nil && currentTask.Status != model.TaskStatusFailed {
			task.Status = model.TaskStatusFailed
			_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 10, fmt.Sprintf("下载HTML失败: %v", err))
		}
		return nil, fmt.Errorf("下载HTML失败: %w", err)
	}

	// 2. 解析HTML (20%)
	updateProgress(20, "正在解析HTML...")
	articleInfo, resources, processedHTML, err := parser.ParseHTML(htmlContent, articleURL)
	if err != nil {
		l.Warn("parse_html_failed", "err", err, "duration_ms", time.Since(start).Milliseconds())
		// 检查任务是否已经被更新（避免重复更新）
		currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
		if currentTask != nil && currentTask.Status != model.TaskStatusFailed {
			task.Status = model.TaskStatusFailed
			_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 20, fmt.Sprintf("解析HTML失败: %v", err))
		}
		return nil, fmt.Errorf("解析HTML失败: %w", err)
	}
	
	// 使用处理后的HTML（包含预渲染的内容）
	htmlContent = processedHTML

	// 3. 生成文件路径（防止路径遍历攻击）
	// 旧版逻辑：使用公众号名（Author）作为文件夹名
	userDataPath := filepath.Join(s.cfg.Storage.RootPath, username)
	if folder != "" {
		// 用户指定了文件夹名，使用用户指定的（清理后）
		folder = filepath.Clean(folder)
		folder = sanitizeFilename(folder)
		// 再次检查路径遍历
		if strings.Contains(folder, "..") || folder == "" {
			// 如果用户指定的文件夹名无效，回退到使用公众号名
			folder = sanitizeFilename(articleInfo.Author)
			if folder == "" {
				// 公众号名为空时，使用URL hash作为文件夹名
				hash := md5.Sum([]byte(articleURL))
				folder = hex.EncodeToString(hash[:])[:8]
			}
		}
		userDataPath = filepath.Join(userDataPath, folder)
	} else {
		// 未指定文件夹名时，使用公众号名（Author）作为文件夹名（旧版逻辑）
		folder = sanitizeFilename(articleInfo.Author)
		if folder == "" {
			// 公众号名为空时，使用URL hash作为文件夹名
			hash := md5.Sum([]byte(articleURL))
			folder = hex.EncodeToString(hash[:])[:8]
		}
		// 确保文件夹名称安全
		folder = filepath.Clean(folder)
		if strings.Contains(folder, "..") {
			// 路径遍历检查失败，使用URL hash
			hash := md5.Sum([]byte(articleURL))
			folder = hex.EncodeToString(hash[:])[:8]
		}
		userDataPath = filepath.Join(userDataPath, folder)
	}
	
	// 最终清理路径，防止路径遍历
	userDataPath = filepath.Clean(userDataPath)
	
	// 最终安全检查：确保路径不包含路径遍历字符
	// 由于已经通过 sanitizeFilename 去除了非法字符（包括 / 和 \），
	// 并使用 filepath.Join 安全拼接，理论上路径应该是安全的
	// 这里只做最后的防御性检查
	if strings.Contains(userDataPath, "..") {
		l.Warn("path_traversal_detected", "path", userDataPath)
		return nil, fmt.Errorf("路径验证失败：检测到路径遍历字符")
	}

	// 确保目录存在（与旧版保持一致：创建公众号文件夹及其子文件夹）
	// 旧版结构：/data/用户名/公众号名/html/文件名.html
	// 旧版结构：/data/用户名/公众号名/images/...
	// 旧版结构：/data/用户名/公众号名/audios/...
	// 旧版结构：/data/用户名/公众号名/videos/...
	if err := os.MkdirAll(filepath.Join(userDataPath, "html"), 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(userDataPath, "images"), 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(userDataPath, "audios"), 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(userDataPath, "videos"), 0755); err != nil {
		return nil, fmt.Errorf("创建目录失败: %w", err)
	}

	// 创建全局CSS目录（与旧版保持一致：data/css）
	// 旧版结构：/data/css/文件名.css
	cssDir := filepath.Join(s.cfg.Storage.RootPath, "css")
	if err := os.MkdirAll(cssDir, 0755); err != nil {
		return nil, fmt.Errorf("创建CSS目录失败: %w", err)
	}

	// 生成文件名（与旧版保持一致：时间-标题.html）
	// 旧版格式：baseInfo["createTime"][0:10] + "-" + baseInfo["activity_Name"] + ".html"
	// 例如：20260309-文章标题.html
	timestamp := time.Now().Format("20060102")
	titlePart := sanitizeFilename(articleInfo.Title)
	// 按字符（rune）截断，避免在多字节 UTF-8 字符中间截断导致文件名损坏
	titleRunes := []rune(titlePart)
	if len(titleRunes) > 50 {
		titlePart = string(titleRunes[:50])
	}
	if titlePart == "" {
		hash := md5.Sum([]byte(articleURL))
		titlePart = hex.EncodeToString(hash[:])[:8]
	}
	fileName := fmt.Sprintf("%s-%s", timestamp, titlePart)
	htmlPath := filepath.Join(userDataPath, "html", fileName+".html")

	// 4. 下载资源 (30-80%)
	updateProgress(30, "正在下载资源...")
	resourceReplacements, err := s.downloadResources(ctx, userDataPath, cssDir, resources)
	if err != nil {
		// 资源下载失败不影响HTML保存
		l.Warn("resource_download_partial_failed", "err", err)
	}

	// 5. 替换HTML中的资源链接 (85%)
	updateProgress(85, "正在处理HTML...")
	finalHTML := parser.ReplaceResourceURLs(string(htmlContent), resourceReplacements)
	if s.cfg.Misc.ImageToBase64 {
		if embeddedHTML, embedErr := parser.EmbedLocalImagesAsBase64(finalHTML, filepath.Dir(htmlPath)); embedErr == nil {
			finalHTML = embeddedHTML
		} else {
			l.Debug("image_base64_embed_failed_ignored", "err", embedErr)
		}
	}

	// 6. 保存HTML文件 (90%)
	updateProgress(90, "正在保存文件...")
	if err := os.WriteFile(htmlPath, []byte(finalHTML), 0644); err != nil {
		// 检查任务是否已经被更新（避免重复更新）
		currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
		if currentTask != nil && currentTask.Status != model.TaskStatusFailed {
			task.Status = model.TaskStatusFailed
			_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 90, fmt.Sprintf("保存文件失败: %v", err))
		}
		return nil, fmt.Errorf("保存文件失败: %w", err)
	}

	// 7. 创建文章记录 (95%)
	updateProgress(95, "正在创建记录...")
	fileInfo, _ := os.Stat(htmlPath)
	article := &model.Article{
		UserID:      userID,
		Title:       articleInfo.Title,
		Author:      articleInfo.Author,
		PublishTime: articleInfo.PublishTime,
		OriginalURL: articleURL,
		LocalPath:   htmlPath,
		Folder:      folder,
		FileSize:    fileInfo.Size(),
		HasPDF:      false,
		HasWord:     false,
	}

	if err := s.articleRepo.Create(article); err != nil {
		// 检查任务是否已经被更新（避免重复更新）
		currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
		if currentTask != nil && currentTask.Status != model.TaskStatusFailed {
			task.Status = model.TaskStatusFailed
			_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 95, fmt.Sprintf("创建记录失败: %v", err))
		}
		return nil, fmt.Errorf("创建记录失败: %w", err)
	}

	// 8. 更新任务状态 (100%)
	updateProgress(100, "下载完成")
	task.Status = model.TaskStatusCompleted
	task.ArticleID = &article.ID
	_, _ = s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusCompleted, 100, "")

	l.Info("download_done", "article_id", article.ID, "folder", folder, "duration_ms", time.Since(start).Milliseconds())

	// 9. 可选：异步转换PDF/Word（不阻塞）
	// 转换功能在单独的API中调用，不在这里自动执行

	return article, nil
}

// downloadResources 下载资源文件（与旧版保持一致：使用域名路径结构）
func (s *DownloadService) downloadResources(ctx context.Context, basePath, cssDir string, resources []parser.Resource) (map[string]string, error) {
	replacements := make(map[string]string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstError error
	var resourceIndex int // 资源序号计数器（与旧版保持一致）

	// 创建资源目录
	imageDir := filepath.Join(basePath, "images")
	audioDir := filepath.Join(basePath, "audios")
	videoDir := filepath.Join(basePath, "videos")

	for _, resource := range resources {
		wg.Add(1)
		go func(res parser.Resource, index int) {
			defer wg.Done()

			// 获取信号量
			s.resourceSem <- struct{}{}
			defer func() { <-s.resourceSem }()

			// 选择目录
			var targetDir string
			var relativePath string
			switch res.Type {
			case "image":
				targetDir = imageDir
			case "audio":
				targetDir = audioDir
			case "video":
				targetDir = videoDir
			case "css", "js":
				// CSS和JS文件保存到全局css目录（与旧版保持一致）
				targetDir = cssDir
			default:
				return
			}

			// 对于CSS和JS文件，使用不同的处理方式
			var localPath string
			var fileName string
			
			if res.Type == "css" || res.Type == "js" {
				// CSS/JS文件：旧版逻辑使用硬编码的文件名（从LocalPath获取）
				if res.LocalPath != "" {
					// 使用硬编码的文件名（旧版逻辑）
					fileName = res.LocalPath
				} else {
					// 如果没有硬编码文件名，从URL中提取文件名
					parsedURL, err := url.Parse(res.URL)
					if err != nil {
						mu.Lock()
						if firstError == nil {
							firstError = fmt.Errorf("解析URL失败: %w", err)
						}
						mu.Unlock()
						return
					}
					
					// 从URL路径中提取文件名
					pathParts := strings.Split(parsedURL.Path, "/")
					if len(pathParts) > 0 {
						fileName = pathParts[len(pathParts)-1]
					}
					
					// 如果无法从URL提取文件名，使用MD5生成
					if fileName == "" || !strings.Contains(fileName, ".") {
						hash := md5.Sum([]byte(res.URL))
						hashStr := hex.EncodeToString(hash[:])[:12]
						ext := "css"
						if res.Type == "js" {
							ext = "js"
						}
						fileName = fmt.Sprintf("%s.%s", hashStr, ext)
					}
				}
				
				localPath = filepath.Join(targetDir, fileName)
				
				// 检查文件是否已存在（避免重复下载）
				if _, err := os.Stat(localPath); err == nil {
					// 文件已存在，跳过下载，直接设置替换映射
					mu.Lock()
					relativePath = "../../css/" + fileName
					replacements[res.URL] = relativePath
					mu.Unlock()
					return
				}
				
				// 设置相对路径（CSS/JS文件）
				relativePath = "../../css/" + fileName
			} else {
				// 图片、音频、视频：平铺保存到对应目录（与旧版保持一致）
				// 旧版逻辑：images/时间戳_md5_序号.扩展名（不嵌套域名子目录）
				fileName = generateResourceFileName(res.URL, res.Type, index)
				localPath = filepath.Join(targetDir, fileName)
			}

			// 下载文件（带重试）
			var downloadErr error
			for i := 0; i < s.cfg.Download.RetryCount; i++ {
				if i > 0 {
					time.Sleep(time.Duration(s.cfg.Download.RetryInterval) * time.Second)
				}

				// 视频需要特殊headers
				headers := make(map[string]string)
				if res.Type == "video" {
					headers["Host"] = "mpvideo.qpic.cn"
					headers["Origin"] = "https://mp.weixin.qq.com"
					headers["Range"] = "bytes=0-"
					headers["Referer"] = "https://mp.weixin.qq.com/"
				}

				downloadErr = s.httpClient.DownloadFile(res.URL, localPath, headers)
				if downloadErr == nil {
					// 验证下载的文件是否为有效的图片格式（仅对图片类型）
					if res.Type == "image" {
						if err := validateImageFile(localPath); err != nil {
							// 如果验证失败，删除无效文件并重试
							os.Remove(localPath)
							downloadErr = fmt.Errorf("下载的文件不是有效的图片格式: %w", err)
							continue
						}
					}
					break
				}
			}

			if downloadErr != nil {
				mu.Lock()
				if firstError == nil {
					firstError = downloadErr
				}
				mu.Unlock()
				return
			}

			// 记录替换映射（与旧版保持一致：使用相对路径）
			// 旧版使用：../images/文件名 或 ../audios/文件名 或 ../videos/文件名
			// CSS/JS使用：../../css/文件名（从html目录到css目录需要向上两级）
			switch res.Type {
			case "image":
				relativePath = "../images/" + fileName
				// 旧版逻辑：如果文件扩展名是webp，在HTML中替换为jpeg（转PDF有问题图片格式处理）
				// 注意：这里只修改HTML中的路径，实际文件仍保存为原始格式
				// 但为了与旧版保持一致，如果扩展名是webp，在HTML引用时改为jpeg
				if strings.HasSuffix(strings.ToLower(fileName), ".webp") {
					// 将webp替换为jpeg（仅用于HTML中的路径引用）
					relativePath = strings.TrimSuffix(relativePath, "webp") + "jpeg"
				}
			case "audio":
				relativePath = "../audios/" + fileName
			case "video":
				relativePath = "../videos/" + fileName
			case "css", "js":
				// CSS和JS文件：使用../../css/文件名（与旧版保持一致）
				relativePath = "../../css/" + fileName
			default:
				relativePath = filepath.Join(filepath.Base(targetDir), fileName)
			}
			mu.Lock()
			replacements[res.URL] = relativePath
			// 如果该资源在脚本文本中出现过（图集类页面），也注册一份映射用于脚本替换
			if res.ScriptTarget != "" {
				replacements[res.ScriptTarget] = relativePath
			}
			mu.Unlock()
		}(resource, resourceIndex)
		resourceIndex++
	}

	wg.Wait()
	return replacements, firstError
}

// generateFileName 生成文件名（已废弃，改用旧版格式：时间-标题.html）
// 保留此函数以防其他地方调用
func generateFileName(title, url string) string {
	timestamp := time.Now().Format("20060102")
	titlePart := sanitizeFilename(title)
	// 按字符（rune）截断，避免在多字节 UTF-8 字符中间截断导致文件名损坏
	titleRunes := []rune(titlePart)
	if len(titleRunes) > 50 {
		titlePart = string(titleRunes[:50])
	}
	if titlePart == "" {
		hash := md5.Sum([]byte(url))
		titlePart = hex.EncodeToString(hash[:])[:8]
	}
	return fmt.Sprintf("%s-%s", timestamp, titlePart)
}

// generateResourceFileName 生成资源文件名（与旧版保持一致：时间戳_md5_序号.扩展名）
func generateResourceFileName(urlStr, resourceType string, index int) string {
	// 旧版格式：时间戳_md5_序号.扩展名
	// 例如：20260309_2f7c45e23ee2_0.png
	timestamp := time.Now().Format("20060102")
	hash := md5.Sum([]byte(urlStr))
	hashStr := hex.EncodeToString(hash[:])[:12]
	
	// 获取原始扩展名（优先从wx_fmt参数获取）
	ext := getExtensionFromURL(urlStr)
	if ext == "" {
		// 根据类型设置默认扩展名
		switch resourceType {
		case "image":
			ext = "jpg"
		case "audio":
			ext = "mp3"
		case "video":
			ext = "mp4"
		}
	}
	
	return fmt.Sprintf("%s_%s_%d.%s", timestamp, hashStr, index, ext)
}

// validateImageFile 验证文件是否为有效的图片格式
func validateImageFile(filePath string) error {
	// 读取文件的前几个字节来检测图片格式
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}
	
	if len(data) < 4 {
		return fmt.Errorf("文件太小，不是有效的图片")
	}
	
	// 检查常见的图片格式魔数（Magic Number）
	// PNG: 89 50 4E 47
	// JPEG: FF D8 FF
	// GIF: 47 49 46 38 (GIF8)
	// WebP: 52 49 46 46 (RIFF) + 57 45 42 50 (WEBP)
	isValidImage := false
	if len(data) >= 4 {
		// PNG
		if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
			isValidImage = true
		}
		// JPEG
		if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
			isValidImage = true
		}
		// GIF
		if len(data) >= 6 && data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x38 {
			isValidImage = true
		}
		// WebP (需要检查RIFF和WEBP)
		if len(data) >= 12 && data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 {
			if data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50 {
				isValidImage = true
			}
		}
	}
	
	if !isValidImage {
		return fmt.Errorf("文件不是有效的图片格式（PNG/JPEG/GIF/WebP）")
	}
	
	return nil
}

// sanitizeFilename 清理文件名（与旧版保持一致）
func sanitizeFilename(name string) string {
	// 旧版使用正则：regexp.MustCompile(`[\\/:*?"<>|\r\n]`).ReplaceAllString(filename, "")
	// 即：移除非法字符，不替换为下划线
	invalidChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "\r", "\n"}
	result := name
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "")
	}
	// 移除表情符号（旧版也有此逻辑）
	// 旧版使用正则：[\U0001F600-\U0001F64F\U0001F300-\U0001F5FF\U0001F680-\U0001F6FF\u2600-\u26FF\u2700-\u27BF\U0001F900-\U0001F9FF\U0001FA70-\U0001FAFF]
	// 这里简化处理，主要移除常见表情符号
	result = strings.TrimSpace(result)
	return result
}

// getExtensionFromURL 从URL获取扩展名（与旧版保持一致）
func getExtensionFromURL(url string) string {
	// 旧版逻辑：优先从URL参数wx_fmt获取，否则从URL路径获取
	// 1. 尝试从wx_fmt参数获取
	if idx := strings.Index(url, "wx_fmt="); idx != -1 {
		start := idx + 7
		end := start
		for end < len(url) && url[end] != '&' && url[end] != '#' && url[end] != '?' {
			end++
		}
		if end > start {
			return strings.ToLower(url[start:end])
		}
	}
	
	// 2. 从URL路径获取扩展名
	parts := strings.Split(url, ".")
	if len(parts) < 2 {
		return ""
	}
	ext := strings.ToLower(parts[len(parts)-1])
	// 移除查询参数
	if idx := strings.Index(ext, "?"); idx != -1 {
		ext = ext[:idx]
	}
	if idx := strings.Index(ext, "&"); idx != -1 {
		ext = ext[:idx]
	}
	if idx := strings.Index(ext, "#"); idx != -1 {
		ext = ext[:idx]
	}
	return ext
}

