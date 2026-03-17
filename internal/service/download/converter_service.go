package download

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/websocket"
	"wxdown-webserver-v3/pkg/converter"
	"wxdown-webserver-v3/pkg/logger"
)

// ConverterService 格式转换服务
type ConverterService struct {
	cfg         *config.Config
	articleRepo *repository.ArticleRepository
	taskRepo    *repository.TaskRepository
	hub         *websocket.Hub
}

// NewConverterService 创建转换服务
func NewConverterService(
	cfg *config.Config,
	articleRepo *repository.ArticleRepository,
	taskRepo *repository.TaskRepository,
	hub *websocket.Hub,
) *ConverterService {
	return &ConverterService{
		cfg:         cfg,
		articleRepo: articleRepo,
		taskRepo:    taskRepo,
		hub:         hub,
	}
}

// ConvertArticle 转换文章格式
func (s *ConverterService) ConvertArticle(ctx context.Context, userID uint, articleID uint, convertType string) error {
	// 获取文章
	article, err := s.articleRepo.GetByID(userID, articleID)
	if err != nil {
		return fmt.Errorf("获取文章失败: %w", err)
	}

	// 创建转换任务
	convertTypeEnum := model.ConvertType(convertType)
	task := &model.Task{
		UserID:     userID,
		TaskType:   model.TaskTypeConvert,
		Status:     model.TaskStatusRunning,
		ArticleID:  &articleID,
		ConvertType: &convertTypeEnum,
		Progress:   0,
	}
	if err := s.taskRepo.Create(task); err != nil {
		return fmt.Errorf("创建任务失败: %w", err)
	}

	l := logger.WithOp(ctx, "convert_article",
		"user_id", userID,
		"task_id", task.ID,
		"article_id", articleID,
		"convert_type", convertType,
	)
	l.Info("convert_start")

	// 使用标志位跟踪是否已经设置了错误信息
	errorSet := false
	defer func() {
		if !errorSet {
			currentTask, _ := s.taskRepo.GetByID(userID, task.ID)
			if currentTask != nil && currentTask.Status == model.TaskStatusRunning {
				s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 100, "转换中断")
			}
		}
	}()

	// 获取HTML文件所在目录
	htmlDir := filepath.Dir(article.LocalPath)
	baseName := filepath.Base(article.LocalPath)
	baseNameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]

	switch convertType {
	case "pdf":
		if !s.cfg.Converter.PDF.Enable {
			l.Warn("convert_pdf_disabled")
			return fmt.Errorf("PDF转换未启用")
		}

		// 生成PDF路径
		pdfDir := filepath.Join(htmlDir, "..", "pdf")
		if err := os.MkdirAll(pdfDir, 0755); err != nil {
			return fmt.Errorf("创建PDF目录失败: %w", err)
		}
		pdfPath := filepath.Join(pdfDir, baseNameWithoutExt+".pdf")

		// 旧版逻辑：通过 HTTP URL 获取，wkhtmltopdf 访问本机 /wx/ 静态路由
		htmlURL := s.generateHTMLURL(article.LocalPath)

		// 调试信息（默认 level=info 时不会输出）
		l.Debug("pdf_convert_debug",
			"html_path", article.LocalPath,
			"html_url", htmlURL,
			"pdf_path", pdfPath,
			"wkhtmltopdf", s.cfg.Converter.PDF.Path,
		)

		// 执行PDF转换（复用旧版逻辑：HTTP模式 + 忽略加载错误）
		runningTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusRunning, 50, "正在转换为PDF...")
		if runningTask != nil && s.hub != nil {
			s.notifyTaskUpdate(runningTask)
		}
		if err := converter.ToPDF(pdfPath, htmlURL, s.cfg.Converter.PDF.Path, s.cfg.Converter.PDF.Options); err != nil {
			errorSet = true
			l.Warn("convert_pdf_failed", "err", err)
			failedTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 50, fmt.Sprintf("PDF转换失败: %v", err))
			if failedTask != nil && s.hub != nil {
				s.notifyTaskUpdate(failedTask)
			}
			return err
		}

		// 更新文章记录
		article.HasPDF = true
		if err := s.articleRepo.Update(userID, article); err != nil {
			errorSet = true
			return fmt.Errorf("更新文章记录失败: %w", err)
		}

		// 更新任务状态并发送 WebSocket 通知
		completedTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusCompleted, 100, "PDF转换完成")
		if completedTask != nil && s.hub != nil {
			s.notifyTaskUpdate(completedTask)
		}
		l.Info("convert_done", "status", string(model.TaskStatusCompleted))

	case "word":
		if !s.cfg.Converter.Word.Enable {
			l.Warn("convert_word_disabled")
			return fmt.Errorf("Word转换未启用")
		}

		// 生成Word路径
		wordDir := filepath.Join(htmlDir, "..", "word")
		if err := os.MkdirAll(wordDir, 0755); err != nil {
			return fmt.Errorf("创建Word目录失败: %w", err)
		}
		wordPath := filepath.Join(wordDir, baseNameWithoutExt+".docx")

		// 执行Word转换
		runningTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusRunning, 50, "正在转换为Word...")
		if runningTask != nil && s.hub != nil {
			s.notifyTaskUpdate(runningTask)
		}
		if err := converter.ToWord(article.LocalPath, wordPath, s.cfg.Converter.Word.Path, s.cfg.Converter.Word.Options); err != nil {
			errorSet = true
			l.Warn("convert_word_failed", "err", err)
			// ToWord 返回的错误已经包含 "Word转换失败: " 前缀，直接使用
			failedTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusFailed, 50, err.Error())
			if failedTask != nil && s.hub != nil {
				s.notifyTaskUpdate(failedTask)
			}
			return err
		}

		// 更新文章记录
		article.HasWord = true
		if err := s.articleRepo.Update(userID, article); err != nil {
			errorSet = true
			return fmt.Errorf("更新文章记录失败: %w", err)
		}

		// 更新任务状态并发送 WebSocket 通知
		completedTask, _ := s.taskRepo.UpdateStatus(userID, task.ID, model.TaskStatusCompleted, 100, "Word转换完成")
		if completedTask != nil && s.hub != nil {
			s.notifyTaskUpdate(completedTask)
		}
		l.Info("convert_done", "status", string(model.TaskStatusCompleted))
	default:
		l.Warn("convert_type_unsupported")
		return fmt.Errorf("不支持的转换类型: %s", convertType)
	}

	return nil
}

// notifyTaskUpdate 通知任务更新（与 TaskQueue 中的逻辑一致）
func (s *ConverterService) notifyTaskUpdate(task *model.Task) {
	if s.hub == nil {
		return
	}

	// 根据任务状态发送不同消息
	var messageType string
	switch task.Status {
	case model.TaskStatusCompleted:
		messageType = "task_completed"
	case model.TaskStatusFailed:
		messageType = "task_failed"
	default:
		messageType = "task_progress"
	}

	messageData := map[string]interface{}{
		"task_id":       task.ID,
		"progress":     task.Progress,
		"status":        string(task.Status),
		"error_message": task.ErrorMessage,
		"article_id":    task.ArticleID,
	}
	// 如果是转换任务，添加转换类型
	if task.TaskType == model.TaskTypeConvert && task.ConvertType != nil {
		messageData["convert_type"] = string(*task.ConvertType)
		messageData["task_type"] = "convert"
	}

	s.hub.SendToUser(task.UserID, messageType, messageData)
}

// generateHTMLURL 生成HTML文件的HTTP访问URL（旧版逻辑）
// 格式：http://127.0.0.1:port/wx/username/公众号名/html/文件名.html
func (s *ConverterService) generateHTMLURL(localPath string) string {
	rootPath := s.cfg.Storage.RootPath
	absRootPath, _ := filepath.Abs(rootPath)
	absRootPath = filepath.Clean(absRootPath)

	absLocalPath, _ := filepath.Abs(localPath)
	absLocalPath = filepath.Clean(absLocalPath)

	relPath, err := filepath.Rel(absRootPath, absLocalPath)
	if err != nil {
		relPath = strings.TrimPrefix(localPath, rootPath)
		relPath = strings.TrimPrefix(relPath, "./data")
		relPath = strings.TrimPrefix(relPath, "data")
	}

	relPath = strings.TrimPrefix(relPath, "/")
	relPath = strings.TrimPrefix(relPath, "\\")
	relPath = filepath.ToSlash(relPath)

	urlPath := "/wx/" + relPath

	protocol := "http"
	port := s.cfg.Server.Port
	basePath := s.cfg.Server.BasePath
	if basePath != "/" {
		urlPath = basePath + urlPath
	}

	// URL编码：只对路径的每个部分进行编码，保留路径分隔符
	parts := strings.Split(urlPath, "/")
	encodedParts := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			encodedParts = append(encodedParts, url.PathEscape(part))
		}
	}
	if len(encodedParts) > 0 {
		urlPath = "/" + strings.Join(encodedParts, "/")
	} else {
		urlPath = "/"
	}

	return fmt.Sprintf("%s://127.0.0.1:%s%s", protocol, port, urlPath)
}
