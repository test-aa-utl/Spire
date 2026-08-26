package main

import (
	"os"

	config "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/models"
	"github.com/test-aa-utl/Spire/common/pkg/database"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/services/push/internal/router"
)

func main() {
	// 端口：优先 PUSH_PORT，其次 SERVER_PORT，最后 8082
	port := os.Getenv("PUSH_PORT")
	if port == "" {
		port = os.Getenv("SERVER_PORT")
		if port == "" {
			port = "8082"
		}
	}
	os.Setenv("SERVER_PORT", port)

	// 初始化配置
	config.InitConfig("push", port)
	defer logger.Close()

	// 初始化数据库（迁移 Video 和 Tags，push 服务不需要 User 表）
	database.InitMySQL("push", &models.Video{}, &models.Tags{})

	// 设置路由
	r := router.SetupPushRouter()

	// 启动服务器
	logger.Info("push 服务启动", "port", port)
	if err := r.Run(":" + port); err != nil {
		logger.Error("push 服务启动失败", "error", err)
	}
}
