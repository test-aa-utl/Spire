package main

import (
	"os"

	config "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/models"
	"github.com/test-aa-utl/Spire/common/pkg/database"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/services/auth/internal/router"
)

func main() {
	// 端口：优先 AUTH_PORT，其次 SERVER_PORT，最后 8081
	port := os.Getenv("AUTH_PORT")
	if port == "" {
		port = os.Getenv("SERVER_PORT")
		if port == "" {
			port = "8081"
		}
	}
	os.Setenv("SERVER_PORT", port)

	// 初始化配置
	config.InitConfig("auth", port)
	defer logger.Close()

	// 初始化数据库（仅迁移 User）
	database.InitMySQL("auth", &models.User{})

	// 初始化 Redis
	database.InitRedis()

	// 设置路由
	r := router.SetupAuthRouter()

	// 启动服务器
	logger.Info("auth 服务启动", "port", port)
	if err := r.Run(":" + port); err != nil {
		logger.Error("auth 服务启动失败", "error", err)
	}
}
