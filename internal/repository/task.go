package repository

import (
	"time"
	"wxdown-webserver-v3/internal/model"

	"gorm.io/gorm"
)

// TaskRepository 任务数据访问
type TaskRepository struct {
	db *gorm.DB
}

// NewTaskRepository 创建任务仓库
func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create 创建任务
func (r *TaskRepository) Create(task *model.Task) error {
	return r.db.Create(task).Error
}

// GetByID 根据ID获取任务（仅限用户自己的）
func (r *TaskRepository) GetByID(userID, id uint) (*model.Task, error) {
	var task model.Task
	err := r.db.Preload("Article").Where("id = ? AND user_id = ?", id, userID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// GetByUserID 获取用户任务列表
func (r *TaskRepository) GetByUserID(userID uint, status model.TaskStatus, page, pageSize int) ([]model.Task, int64, error) {
	var tasks []model.Task
	var total int64

	query := r.db.Model(&model.Task{}).Where("user_id = ?", userID)

	// 状态过滤
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询，预加载文章信息
	offset := (page - 1) * pageSize
	if err := query.Preload("Article").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// Update 更新任务
func (r *TaskRepository) Update(userID uint, task *model.Task) error {
	return r.db.Where("user_id = ?", userID).Save(task).Error
}

// UpdateStatus 更新任务状态（返回更新后的任务）
func (r *TaskRepository) UpdateStatus(userID, id uint, status model.TaskStatus, progress int, errorMsg string) (*model.Task, error) {
	updates := map[string]interface{}{
		"status": status,
		"progress": progress,
	}
	if errorMsg != "" {
		updates["error_message"] = errorMsg
	}
	if status == model.TaskStatusCompleted || status == model.TaskStatusFailed {
		now := time.Now()
		updates["completed_at"] = &now
	}
	
	err := r.db.Model(&model.Task{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(updates).Error
	
	if err != nil {
		return nil, err
	}
	
	// 返回更新后的任务
	task, err := r.GetByID(userID, id)
	return task, err
}

// Delete 删除任务（仅限用户自己的）
func (r *TaskRepository) Delete(userID, id uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Task{}).Error
}

// GetPendingTasks 获取待处理的任务（用于任务队列）
func (r *TaskRepository) GetPendingTasks(limit int) ([]model.Task, error) {
	var tasks []model.Task
	err := r.db.Where("status = ?", model.TaskStatusPending).
		Order("created_at ASC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// GetPendingOrRunningTaskByURL 根据URL获取待处理或运行中的下载任务（仅限用户自己的）
func (r *TaskRepository) GetPendingOrRunningTaskByURL(userID uint, url string) (*model.Task, error) {
	var task model.Task
	err := r.db.Where("url = ? AND user_id = ? AND task_type = ? AND status IN ?", 
		url, userID, model.TaskTypeDownload, 
		[]model.TaskStatus{model.TaskStatusPending, model.TaskStatusRunning}).
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

