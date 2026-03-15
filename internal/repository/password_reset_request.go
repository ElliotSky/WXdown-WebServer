package repository

import (
	"wxdown-webserver-v3/internal/model"

	"gorm.io/gorm"
)

// PasswordResetRequestRepository 找回密码留言仓库
type PasswordResetRequestRepository struct {
	db *gorm.DB
}

// NewPasswordResetRequestRepository 创建仓库
func NewPasswordResetRequestRepository(db *gorm.DB) *PasswordResetRequestRepository {
	return &PasswordResetRequestRepository{db: db}
}

// Create 创建留言
func (r *PasswordResetRequestRepository) Create(req *model.PasswordResetRequest) error {
	return r.db.Create(req).Error
}

// GetAll 获取所有留言（按创建时间倒序）
func (r *PasswordResetRequestRepository) GetAll(page, pageSize int) ([]model.PasswordResetRequest, int64, error) {
	var requests []model.PasswordResetRequest
	var total int64

	// 获取总数
	if err := r.db.Model(&model.PasswordResetRequest{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := r.db.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&requests).Error; err != nil {
		return nil, 0, err
	}

	return requests, total, nil
}


