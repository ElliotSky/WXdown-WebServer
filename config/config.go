package config

import (
	"fmt"
	"os"
	"path/filepath"
	"log/slog"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig `yaml:"database"`
	Storage   StorageConfig   `yaml:"storage"`
	JWT       JWTConfig       `yaml:"jwt"`
	Download  DownloadConfig  `yaml:"download"`
	Converter ConverterConfig `yaml:"converter"`
	Task      TaskConfig      `yaml:"task"`
	Log       LogConfig       `yaml:"log"`
	WebSocket WebSocketConfig `yaml:"websocket"`
	Admin     AdminConfig     `yaml:"admin"`
	Security  SecurityConfig  `yaml:"security"`
	Misc      MiscConfig      `yaml:"misc"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Mode     string `yaml:"mode"` // debug, release
	BasePath string `yaml:"base_path"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type       string         `yaml:"type"` // sqlite, postgres
	SQLitePath string         `yaml:"sqlite_path"`
	Postgres   PostgresConfig `yaml:"postgres"`
}

// PostgresConfig PostgreSQL配置
type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

// StorageConfig 存储配置
type StorageConfig struct {
	RootPath string `yaml:"root_path"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret           string `yaml:"secret"`
	ExpiresIn        int    `yaml:"expires_in"`         // 秒
	RefreshExpiresIn int    `yaml:"refresh_expires_in"` // 秒
}

// DownloadConfig 下载配置
type DownloadConfig struct {
	HTMLConcurrency     int    `yaml:"html_concurrency"`
	ResourceConcurrency int    `yaml:"resource_concurrency"`
	Timeout             int    `yaml:"timeout"` // 秒
	RetryCount          int    `yaml:"retry_count"`
	RetryInterval       int    `yaml:"retry_interval"` // 秒
	UserAgent           string `yaml:"user_agent"`
}

// ConverterConfig 转换器配置
type ConverterConfig struct {
	PDF PDFConfig `yaml:"pdf"`
	Word WordConfig `yaml:"word"`
}

// PDFConfig PDF转换配置
type PDFConfig struct {
	Enable  bool     `yaml:"enable"`
	Path    string   `yaml:"path"`
	Options []string `yaml:"options"`
}

// WordConfig Word转换配置
type WordConfig struct {
	Enable  bool     `yaml:"enable"`
	Path    string   `yaml:"path"`
	Options []string `yaml:"options"`
}

// TaskConfig 任务配置
type TaskConfig struct {
	MaxConcurrent int `yaml:"max_concurrent"`
	Timeout       int `yaml:"timeout"` // 秒
	Retention     int `yaml:"retention"` // 秒
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`       // debug, info, warn, error
	File       string `yaml:"file"`        // 留空输出到控制台；非空写文件
	MaxSize    int    `yaml:"max_size"`     // MB（>0 启用按大小轮转）
	MaxBackups int    `yaml:"max_backups"`  // >0 仅保留最新 N 个轮转文件
	MaxAge     int    `yaml:"max_age"`     // 天（>0 删除超过天数的轮转文件）
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	Enable      bool `yaml:"enable"`
	PingInterval int `yaml:"ping_interval"` // 秒
	ReadTimeout  int `yaml:"read_timeout"`  // 秒
	WriteTimeout int `yaml:"write_timeout"` // 秒
}

// AdminConfig 管理员配置
type AdminConfig struct {
	DefaultUsername string `yaml:"default_username"`
	DefaultPassword string `yaml:"default_password"`
	AllowRegister   bool   `yaml:"allow_register"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	CORSEnable   bool     `yaml:"cors_enable"`
	CORSOrigins  []string `yaml:"cors_origins"`
	RateLimitEnable bool  `yaml:"rate_limit_enable"`
	RateLimit    int     `yaml:"rate_limit"` // 请求/秒
}

// MiscConfig 其他配置
type MiscConfig struct {
	OpenBrowser     bool `yaml:"open_browser"`
	ImageToBase64   bool `yaml:"image_to_base64"`
}

var globalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	// 如果未指定路径，尝试多个默认位置
	if configPath == "" {
		possiblePaths := []string{
			"config/config.yaml",
			"config.yaml",
			"./config/config.yaml",
			"./config.yaml",
		}

		for _, path := range possiblePaths {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}

		if configPath == "" {
			return nil, fmt.Errorf("配置文件未找到，请指定配置文件路径")
		}
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析YAML
	config := &Config{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认值
	setDefaults(config)

	// 验证配置
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("配置验证失败: %w", err)
	}

	globalConfig = config
	return config, nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	if globalConfig == nil {
		// 配置未初始化属于启动/编程错误：直接输出到控制台（stderr）
		_, _ = fmt.Fprintln(os.Stderr, "配置未初始化，请先调用 LoadConfig")
		os.Exit(1)
	}
	return globalConfig
}

// setDefaults 设置默认值
func setDefaults(config *Config) {
	if config.Server.Host == "" {
		config.Server.Host = "0.0.0.0"
	}
	if config.Server.Port == "" {
		config.Server.Port = "8080"
	}
	if config.Server.Mode == "" {
		config.Server.Mode = "debug"
	}
	if config.Server.BasePath == "" {
		config.Server.BasePath = "/"
	}

	if config.Database.Type == "" {
		config.Database.Type = "sqlite"
	}
	if config.Database.SQLitePath == "" {
		config.Database.SQLitePath = "./data/wxdown.db"
	}

	if config.Storage.RootPath == "" {
		config.Storage.RootPath = "./data"
	}

	if config.JWT.Secret == "" {
		config.JWT.Secret = "change-me-in-production"
	}
	if config.JWT.ExpiresIn == 0 {
		config.JWT.ExpiresIn = 3600
	}
	if config.JWT.RefreshExpiresIn == 0 {
		config.JWT.RefreshExpiresIn = 86400
	}

	if config.Download.HTMLConcurrency == 0 {
		config.Download.HTMLConcurrency = 10
	}
	if config.Download.ResourceConcurrency == 0 {
		config.Download.ResourceConcurrency = 20
	}
	if config.Download.Timeout == 0 {
		config.Download.Timeout = 60
	}
	if config.Download.RetryCount == 0 {
		config.Download.RetryCount = 3
	}
	if config.Download.RetryInterval == 0 {
		config.Download.RetryInterval = 5
	}
	if config.Download.UserAgent == "" {
		config.Download.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
	}

	if config.Task.MaxConcurrent == 0 {
		config.Task.MaxConcurrent = 5
	}
	if config.Task.Timeout == 0 {
		config.Task.Timeout = 3600
	}
	if config.Task.Retention == 0 {
		config.Task.Retention = 86400
	}

	if config.Log.Level == "" {
		config.Log.Level = "info"
	}

	if config.WebSocket.PingInterval == 0 {
		config.WebSocket.PingInterval = 30
	}
	if config.WebSocket.ReadTimeout == 0 {
		config.WebSocket.ReadTimeout = 60
	}
	if config.WebSocket.WriteTimeout == 0 {
		config.WebSocket.WriteTimeout = 60
	}

	if config.Admin.DefaultUsername == "" {
		config.Admin.DefaultUsername = "admin"
	}
	if config.Admin.DefaultPassword == "" {
		config.Admin.DefaultPassword = "admin123"
	}

	if len(config.Security.CORSOrigins) == 0 {
		config.Security.CORSOrigins = []string{"*"}
	}
	if config.Security.RateLimit == 0 {
		config.Security.RateLimit = 100
	}
}

// validateConfig 验证配置
func validateConfig(config *Config) error {
	if config.JWT.Secret == "change-me-in-production" || len(config.JWT.Secret) < 32 {
		// 注意：此处发生在 logger.Init 之前，不能依赖 pkg/logger（避免循环依赖）。
		// logger.Init 完成后会接管 slog.Default 的输出格式。
		slog.Warn("JWT密钥未设置或太短，生产环境请使用强密钥（至少32字符）", "op", "config_jwt_secret_weak")
	}

	// 确保数据目录存在
	if err := os.MkdirAll(config.Storage.RootPath, 0755); err != nil {
		return fmt.Errorf("创建数据目录失败: %w", err)
	}

	// 确保SQLite数据库目录存在
	if config.Database.Type == "sqlite" {
		dbDir := filepath.Dir(config.Database.SQLitePath)
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}

	return nil
}

