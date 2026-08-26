package main

import (
	"os"

	config "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/models"
	"github.com/test-aa-utl/Spire/common/pkg/database"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/services/file/internal/router"
)

func main() {
	// 端口：优先 FILE_PORT，其次 SERVER_PORT，最后 8083
	port := os.Getenv("FILE_PORT")
	if port == "" {
		port = os.Getenv("SERVER_PORT")
		if port == "" {
			port = "8083"
		}
	}
	os.Setenv("SERVER_PORT", port)

	// 初始化配置
	config.InitConfig("file", port)
	defer logger.Close()

	// 初始化数据库（迁移 Video 和 Tags，file 服务不需要 User 表和 Redis）
	database.InitMySQL("file", &models.Video{}, &models.Tags{})

	// 设置路由
	r := router.SetupFileRouter()

	// 启动服务器
	logger.Info("file 服务启动", "port", port)
	if err := r.Run(":" + port); err != nil {
		logger.Error("file 服务启动失败", "error", err)
	}
}
