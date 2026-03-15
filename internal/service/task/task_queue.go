package task

import (
	"context"
	"sync"
	"time"
	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/service/download"
	"wxdown-webserver-v3/internal/websocket"
)

// TaskQueue 任务队列
type TaskQueue struct {
	cfg          *config.Config
	taskRepo     *repository.TaskRepository
	userRepo     *repository.UserRepository
	downloadSvc  *download.DownloadService
	hub          *websocket.Hub
	workers      int
	taskChan     chan *model.Task
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewTaskQueue 创建任务队列
func NewTaskQueue(
	cfg *config.Config,
	taskRepo *repository.TaskRepository,
	userRepo *repository.UserRepository,
	downloadSvc *download.DownloadService,
	hub *websocket.Hub,
) *TaskQueue {
	ctx, cancel := context.WithCancel(context.Background())
	return &TaskQueue{
		cfg:         cfg,
		taskRepo:    taskRepo,
		userRepo:    userRepo,
		downloadSvc: downloadSvc,
		hub:         hub,
		workers:     cfg.Task.MaxConcurrent,
		taskChan:    make(chan *model.Task, 100),
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start 启动任务队列
func (q *TaskQueue) Start() {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker()
	}
}

// Stop 停止任务队列（优雅关闭）
func (q *TaskQueue) Stop() {
	// 取消context，停止接收新任务
	q.cancel()
	
	// 等待所有任务处理完成
	// 给一个超时时间，避免无限等待
	maxWaitTime := 30 // 最多等待30秒
	waitInterval := 100 // 每100ms检查一次
	
	for i := 0; i < maxWaitTime*10; i++ {
		if len(q.taskChan) == 0 {
			// 队列为空，可以安全关闭
			break
		}
		time.Sleep(time.Duration(waitInterval) * time.Millisecond)
	}
	
	// 关闭channel
	close(q.taskChan)
	
	// 等待所有worker完成
	q.wg.Wait()
}

// AddTask 添加任务到队列
func (q *TaskQueue) AddTask(task *model.Task) error {
	// 创建任务记录
	if err := q.taskRepo.Create(task); err != nil {
		return err
	}

	// 添加到队列
	select {
	case q.taskChan <- task:
		return nil
	case <-q.ctx.Done():
		return q.ctx.Err()
	default:
		return nil // 队列满时返回nil，任务已在数据库中
	}
}

// worker 工作协程
func (q *TaskQueue) worker() {
	defer q.wg.Done()

	for {
		select {
		case task, ok := <-q.taskChan:
			if !ok {
				return
			}
			q.processTask(task)
		case <-q.ctx.Done():
			return
		}
	}
}

// processTask 处理任务
func (q *TaskQueue) processTask(task *model.Task) {
	// 更新状态为运行中
	updatedTask, _ := q.taskRepo.UpdateStatus(task.UserID, task.ID, model.TaskStatusRunning, 0, "")
	if updatedTask != nil {
		q.notifyTaskUpdate(updatedTask)
	}

	// 获取用户信息
	user, err := q.userRepo.GetByID(task.UserID)
	if err != nil {
		failedTask, _ := q.taskRepo.UpdateStatus(task.UserID, task.ID, model.TaskStatusFailed, 0, "用户不存在")
		if failedTask != nil {
			q.notifyTaskUpdate(failedTask)
		}
		return
	}

	// 根据任务类型处理
	switch task.TaskType {
	case model.TaskTypeDownload:
		_, err = q.downloadSvc.DownloadArticle(q.ctx, task, user.Username, "")
		if err != nil {
			// 检查任务是否已经被标记为失败（避免重复通知）
			currentTask, _ := q.taskRepo.GetByID(task.UserID, task.ID)
			if currentTask != nil && currentTask.Status != model.TaskStatusFailed {
				// 只有在状态不是失败时才更新（DownloadArticle内部可能已经更新了状态）
				failedTask, _ := q.taskRepo.UpdateStatus(task.UserID, task.ID, model.TaskStatusFailed, 0, err.Error())
				if failedTask != nil {
					q.notifyTaskUpdate(failedTask)
				}
			}
			return
		}
		// 重新获取任务以获取最新状态
		updatedTask, _ := q.taskRepo.GetByID(task.UserID, task.ID)
		if updatedTask != nil {
			// 只有在状态改变时才通知（避免重复通知）
			if updatedTask.Status == model.TaskStatusCompleted {
				q.notifyTaskUpdate(updatedTask)
			}
		}
	default:
		failedTask, _ := q.taskRepo.UpdateStatus(task.UserID, task.ID, model.TaskStatusFailed, 0, "不支持的任务类型")
		if failedTask != nil {
			q.notifyTaskUpdate(failedTask)
		}
	}
}

// notifyTaskUpdate 通知任务更新
func (q *TaskQueue) notifyTaskUpdate(task *model.Task) {
	if q.hub == nil {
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
	
	q.hub.SendToUser(task.UserID, messageType, messageData)
}

