package model

import (
	"time"

	"gorm.io/gorm"
)

// Article 文章模型
type Article struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"index;not null" json:"user_id"`
	Title       string    `gorm:"size:500;not null" json:"title"`
	Author      string    `gorm:"size:100" json:"author"`
	PublishTime *time.Time `gorm:"type:datetime" json:"publish_time"`
	OriginalURL string    `gorm:"type:text;not null" json:"original_url"`
	LocalPath   string    `gorm:"type:text;not null" json:"local_path"`
	Folder      string    `gorm:"size:255;index" json:"folder"`
	FileSize    int64     `gorm:"default:0" json:"file_size"`
	HasPDF      bool      `gorm:"default:0" json:"has_pdf"`
	HasWord     bool      `gorm:"default:0" json:"has_word"`
	IsArchived  bool      `gorm:"default:false;index" json:"is_archived"`
	ArchivedAt  *time.Time `gorm:"type:datetime" json:"archived_at,omitempty"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (Article) TableName() string {
	return "articles"
}

// BeforeCreate 创建前钩子
func (a *Article) BeforeCreate(tx *gorm.DB) error {
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	return nil
}

// BeforeUpdate 更新前钩子
func (a *Article) BeforeUpdate(tx *gorm.DB) error {
	a.UpdatedAt = time.Now()
	return nil
}

