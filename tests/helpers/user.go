package helpers

import (
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/pkg/auth"

	"gorm.io/gorm"
)

// CreateTestUserDirect 直接在数据库中创建测试用户（避免循环依赖）
func CreateTestUserDirect(db *gorm.DB, username, password string) (*model.User, error) {
	// 加密密码
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username:     username,
		PasswordHash: passwordHash,
		Email:        username + "@test.com",
		Role:         "user",
	}

	if err := db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

