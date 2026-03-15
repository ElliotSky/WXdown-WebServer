package helpers

import (
	"wxdown-webserver-v3/pkg/auth"
)

// NewTestJWTManager 创建测试用的JWT管理器
func NewTestJWTManager() *auth.JWTManager {
	return auth.NewJWTManager("test-secret-key", 3600, 7200)
}

