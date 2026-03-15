package model

import "time"

// PasswordResetRequest 找回密码留言
type PasswordResetRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Username  string    `gorm:"size:50;not null" json:"username"`
	Message   string    `gorm:"size:255;not null" json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func (PasswordResetRequest) TableName() string {
	return "password_reset_requests"
}


