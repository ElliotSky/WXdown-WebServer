package helpers

import (
	"os"
	"wxdown-webserver-v3/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SetupTestDB 创建测试数据库
func SetupTestDB() (*gorm.DB, error) {
	// 使用内存数据库进行测试
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.User{},
		&model.Article{},
		&model.Task{},
	); err != nil {
		return nil, err
	}

	return db, nil
}

// SetupTestDBWithFile 创建基于文件的测试数据库（用于集成测试）
func SetupTestDBWithFile() (*gorm.DB, string, error) {
	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "test_*.db")
	if err != nil {
		return nil, "", err
	}
	tmpFile.Close()

	dbPath := tmpFile.Name()
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		os.Remove(dbPath)
		return nil, "", err
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.User{},
		&model.Article{},
		&model.Task{},
	); err != nil {
		os.Remove(dbPath)
		return nil, "", err
	}

	return db, dbPath, nil
}

// CleanupTestDB 清理测试数据库文件
func CleanupTestDB(dbPath string) {
	if dbPath != "" {
		os.Remove(dbPath)
	}
}

// CreateTestUser 创建测试用户（需要在测试中传入repository和service）
// 这个函数已移除，避免循环依赖
// 请在测试中直接使用 repository 和 service

