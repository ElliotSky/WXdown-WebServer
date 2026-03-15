package user

import (
	"time"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
)

// PasswordResetService 找回密码留言服务
type PasswordResetService struct {
	repo *repository.PasswordResetRequestRepository
}

func NewPasswordResetService(repo *repository.PasswordResetRequestRepository) *PasswordResetService {
	return &PasswordResetService{repo: repo}
}

// CreateRequest 创建留言
func (s *PasswordResetService) CreateRequest(userID uint, username, message string) error {
	req := &model.PasswordResetRequest{
		UserID:    userID,
		Username:  username,
		Message:   message,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(req)
}


