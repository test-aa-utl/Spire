package database

import (
	"fmt"

	config "github.com/test-aa-utl/Spire/internal/configs"
	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/pkg/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

// 初始化 Mysql 连接
func InitMySQL() {
	cfg := config.AppConfig.Database
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)

	// 根据日志级别设置 GORM 日志
	gormLogLevel := gormlogger.Warn
	if config.AppConfig.Log.Level == "debug" {
		gormLogLevel = gormlogger.Info
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		logger.Error("数据库连接失败，服务将继续运行，但数据库功能不可用", "host", cfg.Host, "error", err)
		DB = nil
		return
	}

	// 自动迁移
	err = DB.AutoMigrate(&model.User{}, &model.Tags{}, &model.Video{})
	if err != nil {
		logger.Error("数据库迁移失败，服务将继续运行，但数据库功能不可用", "error", err)
		DB = nil
		return
	}

	logger.Info("数据库连接成功", "host", cfg.Host, "db", cfg.DBName)
}
