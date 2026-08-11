package config

import (
	"os"
	"strconv"

	"github.com/test-aa-utl/Spire/pkg/logger"

	"github.com/joho/godotenv"
)

// Config 配置
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Log      LogConfig
	Upload   UploadConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port    string
	BaseURL string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// RedisConfig 缓存配置
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret        string
	AccessExpire  int // 分钟
	RefreshExpire int // 小时
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string // debug / info / warn / error
	Dir    string // 日志目录
	MaxAge int    // 保留天数
}

// UploadConfig 上传配置
type UploadConfig struct {
	Dir     string // 上传文件存储目录
	MaxSize int64  // 单文件最大大小（MB）
}

var AppConfig *Config

// 初始化配置
// 返回：
//
//	-error: 错误
//
// 示例：
//
//	InitConfig()
func InitConfig() {
	err := godotenv.Load(".env")
	if err != nil {
		logger.Warn(".env 文件未找到，使用环境变量和默认值")
	}

	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	accessExpire, _ := strconv.Atoi(getEnv("ACCESS_TOKEN_EXPIRE", "15"))
	refreshExpire, _ := strconv.Atoi(getEnv("REFRESH_TOKEN_EXPIRE", "720"))
	logMaxAge, _ := strconv.Atoi(getEnv("LOG_MAX_AGE", "30"))
	uploadMaxSize, _ := strconv.ParseInt(getEnv("UPLOAD_MAX_SIZE", "500"), 10, 64)

	AppConfig = &Config{
		Server: ServerConfig{
			Port:    getEnv("SERVER_PORT", "8080"),
			BaseURL: getEnv("BASE_URL", "http://localhost:8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", "123456"),
			DBName:   getEnv("DB_NAME", "enterprise_gin"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		JWT: JWTConfig{
			Secret:        getEnv("JWT_SECRET", "default-secret"),
			AccessExpire:  accessExpire,
			RefreshExpire: refreshExpire,
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Dir:    getEnv("LOG_DIR", "logs"),
			MaxAge: logMaxAge,
		},
		Upload: UploadConfig{
			Dir:     getEnv("UPLOAD_DIR", "uploads"),
			MaxSize: uploadMaxSize,
		},
	}

	// 初始化日志
	err = logger.Init(logger.Config{
		Level:  AppConfig.Log.Level,
		Dir:    AppConfig.Log.Dir,
		MaxAge: AppConfig.Log.MaxAge,
	})
	if err != nil {
		// logger 初始化失败只能用标准 log 了
		println("日志初始化失败:", err.Error())
		return
	}

	logger.Info("配置加载完成")
}

// getEnv 获取环境
// 参数：
//
//	-key: 键
//	-defaultValue: 默认值
//
// 返回：
//
//	-string: 值
//
// 示例：
//
//	getEnv("SERVER_PORT", "8080")
//	getEnv("DB_HOST", "localhost")
//	getEnv("DB_PORT", "3306")
//	getEnv("DB_USER", "root")
//	getEnv("DB_PASSWORD", "123456")
//	getEnv("DB_NAME", "enterprise_gin")
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
