package handlers

import (
	"net/http"
	"strings"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/service/collection"
	"wxdown-webserver-v3/internal/service/task"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// DownloadHandler 下载处理器
type DownloadHandler struct {
	taskQueue        *task.TaskQueue
	articleRepo      *repository.ArticleRepository
	taskRepo         *repository.TaskRepository
	collectionService *collection.CollectionService
}

// NewDownloadHandler 创建下载处理器
func NewDownloadHandler(taskQueue *task.TaskQueue, articleRepo *repository.ArticleRepository, taskRepo *repository.TaskRepository) *DownloadHandler {
	return &DownloadHandler{
		taskQueue:         taskQueue,
		articleRepo:      articleRepo,
		taskRepo:         taskRepo,
		collectionService: collection.NewCollectionService(),
	}
}

// DownloadRequest 下载请求
type DownloadRequest struct {
	URL    string `json:"url" binding:"required,max=2048"`
	Folder string `json:"folder" binding:"omitempty,max=255"` // 可选文件夹
}

// DownloadResponse 下载响应
type DownloadResponse struct {
	TaskID uint `json:"task_id"`
}

// DownloadArticle 下载单个文章
func (h *DownloadHandler) DownloadArticle(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	userID := middleware.GetUserID(c)

	var req DownloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("download_bad_request", "user_id", userID, "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "download_bad_request", err, "user_id", userID)
		return
	}

	// 验证URL
	if err := ValidateURL(req.URL); err != nil {
		l.Warn("download_url_invalid", "user_id", userID, "url", req.URL, "err", err)
		response.Error(c, http.StatusBadRequest, "URL验证失败", "download_url_invalid", err, "user_id", userID, "url", req.URL)
		return
	}

	// 验证文件夹名称（如果提供）
	if req.Folder != "" {
		if err := ValidateFolder(req.Folder); err != nil {
			l.Warn("download_folder_invalid", "user_id", userID, "folder", req.Folder, "err", err)
			response.Error(c, http.StatusBadRequest, "文件夹名称验证失败", "download_folder_invalid", err, "user_id", userID, "folder", req.Folder)
			return
		}
	}

	// 检查是否已存在相同URL的文章
	existingArticle, err := h.articleRepo.GetByURL(userID, req.URL)
	if err == nil && existingArticle != nil {
		l.Info("download_conflict_article_exists", "user_id", userID, "url", req.URL, "article_id", existingArticle.ID)
		c.JSON(http.StatusConflict, gin.H{
			"code":    409,
			"message": "该URL的文章已存在",
			"data": gin.H{
				"article_id": existingArticle.ID,
				"title":      existingArticle.Title,
			},
		})
		return
	}

	// 检查是否有相同URL的待处理或运行中的任务
	existingTask, err := h.taskRepo.GetPendingOrRunningTaskByURL(userID, req.URL)
	if err == nil && existingTask != nil {
		l.Info("download_conflict_task_exists", "user_id", userID, "url", req.URL, "task_id", existingTask.ID, "status", existingTask.Status)
		c.JSON(http.StatusConflict, gin.H{
			"code":    409,
			"message": "该URL的下载任务已存在或正在处理中",
			"data": gin.H{
				"task_id": existingTask.ID,
				"status":   existingTask.Status,
			},
		})
		return
	}

	// 检查是否为合集URL
	if strings.Contains(req.URL, "appmsgalbum") || strings.Contains(req.URL, "homepage") {
		// 解析合集
		collectionResults, err := h.collectionService.ParseCollection(req.URL)
		if err != nil {
			l.Error("download_collection_parse_failed", "user_id", userID, "url", req.URL, "err", err)
			response.Error(c, http.StatusInternalServerError, "解析合集失败", "download_collection_parse_failed", err, "user_id", userID, "url", req.URL)
			return
		}

		// 批量创建任务
		var taskIDs []uint
		var totalURLs int
		var skipped int
		var conflicts int

		for _, result := range collectionResults {
			// 确定文件夹名称
			folderName := req.Folder
			if folderName == "" {
				folderName = result.Name
			}

			l.Info("download_collection_parsed", "user_id", userID, "name", result.Name, "count", len(result.URLs))
			totalURLs += len(result.URLs)

			for _, articleURL := range result.URLs {
				// 检查是否已存在相同URL的文章
				existingArticle, err := h.articleRepo.GetByURL(userID, articleURL)
				if err == nil && existingArticle != nil {
					conflicts++
					continue
				}

				// 检查是否有相同URL的待处理或运行中的任务
				existingTask, err := h.taskRepo.GetPendingOrRunningTaskByURL(userID, articleURL)
				if err == nil && existingTask != nil {
					conflicts++
					continue
	}

	// 创建任务
				newTask := &model.Task{
					UserID:   userID,
					TaskType: model.TaskTypeDownload,
					Status:   model.TaskStatusPending,
					URL:      articleURL,
					Progress: 0,
				}

				if err := h.taskQueue.AddTask(newTask); err != nil {
					skipped++
					l.Warn("download_task_create_failed", "user_id", userID, "url", articleURL, "err", err)
					continue
				}

				taskIDs = append(taskIDs, newTask.ID)
			}
		}

		l.Info("download_collection_tasks_created",
			"user_id", userID,
			"collections", len(collectionResults),
			"total_urls", totalURLs,
			"success", len(taskIDs),
			"skipped", skipped,
			"conflicts", conflicts,
		)
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"message": "合集解析成功",
			"data": gin.H{
				"task_ids":      taskIDs,
				"total_urls":    totalURLs,
				"success":       len(taskIDs),
				"skipped":       skipped,
				"conflicts":     conflicts,
				"collections":   len(collectionResults),
			},
		})
		return
	}

	// 普通文章URL，创建单个任务
	newTask := &model.Task{
		UserID:   userID,
		TaskType: model.TaskTypeDownload,
		Status:   model.TaskStatusPending,
		URL:      req.URL,
		Progress: 0,
	}

	// 添加到任务队列
	if err := h.taskQueue.AddTask(newTask); err != nil {
		l.Error("download_task_create_failed", "user_id", userID, "url", req.URL, "err", err)
		response.Error(c, http.StatusInternalServerError, "创建下载任务失败", "download_task_create_failed", err, "user_id", userID, "url", req.URL)
		return
	}

	l.Info("download_task_created", "user_id", userID, "task_id", newTask.ID, "url", req.URL)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": DownloadResponse{
			TaskID: newTask.ID,
		},
	})
}

// BatchDownloadRequest 批量下载请求
type BatchDownloadRequest struct {
	URLs   []string `json:"urls" binding:"required"`
	Folder string   `json:"folder" binding:"omitempty,max=255"` // 可选文件夹
}

// BatchDownload 批量下载
func (h *DownloadHandler) BatchDownload(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	userID := middleware.GetUserID(c)

	var req BatchDownloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("batch_download_bad_request", "user_id", userID, "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "batch_download_bad_request", err, "user_id", userID)
		return
	}

	// 验证批量URL列表
	if err := ValidateBatchURLs(req.URLs); err != nil {
		l.Warn("batch_download_urls_invalid", "user_id", userID, "err", err)
		response.Error(c, http.StatusBadRequest, "批量URL验证失败", "batch_download_urls_invalid", err, "user_id", userID)
		return
	}

	// 验证文件夹名称（如果提供）
	if req.Folder != "" {
		if err := ValidateFolder(req.Folder); err != nil {
			l.Warn("batch_download_folder_invalid", "user_id", userID, "folder", req.Folder, "err", err)
			response.Error(c, http.StatusBadRequest, "文件夹名称验证失败", "batch_download_folder_invalid", err, "user_id", userID, "folder", req.Folder)
			return
		}
	}

	var taskIDs []uint
	var skipped []string
	var conflicts []string

	for _, url := range req.URLs {
		// 检查是否已存在相同URL的文章
		existingArticle, err := h.articleRepo.GetByURL(userID, url)
		if err == nil && existingArticle != nil {
			conflicts = append(conflicts, url)
			continue
		}

		// 检查是否有相同URL的待处理或运行中的任务
		existingTask, err := h.taskRepo.GetPendingOrRunningTaskByURL(userID, url)
		if err == nil && existingTask != nil {
			conflicts = append(conflicts, url)
			continue
		}

		// 创建任务
		newTask := &model.Task{
			UserID:   userID,
			TaskType: model.TaskTypeDownload,
			Status:   model.TaskStatusPending,
			URL:      url,
			Progress: 0,
		}

		if err := h.taskQueue.AddTask(newTask); err != nil {
			skipped = append(skipped, url)
			l.Warn("batch_download_task_create_failed", "user_id", userID, "url", url, "err", err)
			continue // 跳过失败的任务
		}

		taskIDs = append(taskIDs, newTask.ID)
	}

	l.Info("batch_download_tasks_created",
		"user_id", userID,
		"total", len(req.URLs),
		"success", len(taskIDs),
		"skipped", len(skipped),
		"conflicts", len(conflicts),
	)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"task_ids":    taskIDs,
			"total":       len(req.URLs),
			"success":     len(taskIDs),
			"skipped":     len(skipped),
			"conflicts":   len(conflicts),
			"conflict_urls": conflicts,
		},
	})
}

