package database

import (
	"fmt"

	configs "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/pkg/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitMySQL 初始化 MySQL 连接。
// serviceName 用于日志标识。
func InitMySQL(serviceName string, models ...interface{}) {
	cfg := configs.AppConfig.Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)

	// 根据日志级别设置 GORM 日志
	gormLogLevel := gormlogger.Warn
	if configs.AppConfig.Log.Level == "debug" {
		gormLogLevel = gormlogger.Info
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		logger.Error("数据库连接失败，服务将继续运行，但数据库功能不可用", "service", serviceName, "host", cfg.Host, "error", err)
		DB = nil
		return
	}

	// 自动迁移 — 由调用方指定需要迁移的 model
	if len(models) > 0 {
		if err := DB.AutoMigrate(models...); err != nil {
			logger.Error("数据库迁移失败，服务将继续运行，但数据库功能不可用", "service", serviceName, "error", err)
			DB = nil
			return
		}
	}

	logger.Info("数据库连接成功", "service", serviceName, "host", cfg.Host, "db", cfg.DBName)
}
