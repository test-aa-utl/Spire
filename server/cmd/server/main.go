package main

import (
	config "github.com/test-aa-utl/Spire/internal/configs"
	"github.com/test-aa-utl/Spire/internal/router"
	"github.com/test-aa-utl/Spire/pkg/database"
	"github.com/test-aa-utl/Spire/pkg/logger"
)

func main() {
	// 初始化配置
	config.InitConfig()
	defer logger.Close()

	// 初始化数据库
	database.InitMySQL()
	database.InitRedis()

	// 设置路由
	r := router.SetupRouter()

	// 启动服务器
	port := config.AppConfig.Server.Port
	logger.Info("服务启动", "port", port)
	if err := r.Run(":" + port); err != nil {
		logger.Error("服务启动失败", "error", err)
	}
}