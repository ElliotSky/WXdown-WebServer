package model

import (
	"time"

	"gorm.io/gorm"
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// TaskType 任务类型
type TaskType string

const (
	TaskTypeDownload TaskType = "download"
	TaskTypeConvert  TaskType = "convert"
)

// ConvertType 转换类型（仅用于转换任务）
type ConvertType string

const (
	ConvertTypePDF  ConvertType = "pdf"
	ConvertTypeWord ConvertType = "word"
)

// Task 任务模型
type Task struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	UserID       uint        `gorm:"index;not null" json:"user_id"`
	TaskType     TaskType    `gorm:"size:20;not null" json:"task_type"`
	Status       TaskStatus  `gorm:"size:20;default:pending;index" json:"status"`
	ArticleID    *uint       `gorm:"index" json:"article_id,omitempty"`
	URL          string      `gorm:"type:text" json:"url,omitempty"`
	ConvertType  *ConvertType `gorm:"size:20" json:"convert_type,omitempty"` // 转换类型：pdf 或 word（仅用于转换任务）
	Progress     int         `gorm:"default:0" json:"progress"` // 0-100
	ErrorMessage string      `gorm:"type:text" json:"error_message,omitempty"`
	CreatedAt    time.Time   `gorm:"index" json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	CompletedAt  *time.Time  `gorm:"type:datetime" json:"completed_at,omitempty"`
	
	// 关联
	User    User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Article *Article `gorm:"foreignKey:ArticleID" json:"article,omitempty"`
}

// TableName 指定表名
func (Task) TableName() string {
	return "tasks"
}

// BeforeCreate 创建前钩子
func (t *Task) BeforeCreate(tx *gorm.DB) error {
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	if t.Status == "" {
		t.Status = TaskStatusPending
	}
	return nil
}

// BeforeUpdate 更新前钩子
func (t *Task) BeforeUpdate(tx *gorm.DB) error {
	t.UpdatedAt = time.Now()
	
	// 如果状态变为完成或失败，设置完成时间
	if (t.Status == TaskStatusCompleted || t.Status == TaskStatusFailed) && t.CompletedAt == nil {
		now := time.Now()
		t.CompletedAt = &now
	}
	
	return nil
}

// IsFinished 判断任务是否已完成（成功或失败）
func (t *Task) IsFinished() bool {
	return t.Status == TaskStatusCompleted || 
		   t.Status == TaskStatusFailed || 
		   t.Status == TaskStatusCancelled
}

