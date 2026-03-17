package handlers

import (
	"net/http"
	"strconv"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// TaskHandler 任务处理器
type TaskHandler struct {
	taskRepo *repository.TaskRepository
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(taskRepo *repository.TaskRepository) *TaskHandler {
	return &TaskHandler{
		taskRepo: taskRepo,
	}
}

// GetTasks 获取任务列表
func (h *TaskHandler) GetTasks(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	userID := middleware.GetUserID(c)

	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := model.TaskStatus(c.Query("status"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	tasks, total, err := h.taskRepo.GetByUserID(userID, status, page, pageSize)
	if err != nil {
		l.Error("task_list_failed", "user_id", userID, "status", status, "page", page, "page_size", pageSize, "err", err)
		response.Error(c, http.StatusInternalServerError, "获取任务列表失败", "task_list_failed", err, "user_id", userID, "status", status, "page", page, "page_size", pageSize)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":      tasks,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetTask 获取任务详情
func (h *TaskHandler) GetTask(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		l.Warn("task_get_bad_id", "user_id", userID, "id", c.Param("id"), "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	task, err := h.taskRepo.GetByID(userID, uint(id))
	if err != nil {
		l.Warn("task_get_not_found", "user_id", userID, "task_id", id, "err", err)
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "任务不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": task,
	})
}

// DeleteTask 删除任务
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	userID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		l.Warn("task_delete_bad_id", "user_id", userID, "id", c.Param("id"), "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的任务ID",
		})
		return
	}

	if err := h.taskRepo.Delete(userID, uint(id)); err != nil {
		l.Error("task_delete_failed", "user_id", userID, "task_id", id, "err", err)
		response.Error(c, http.StatusInternalServerError, "删除任务失败", "task_delete_failed", err, "user_id", userID, "task_id", id)
		return
	}

	l.Info("task_delete_success", "user_id", userID, "task_id", id)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

