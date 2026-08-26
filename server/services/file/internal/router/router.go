package router

import (
	"github.com/gin-gonic/gin"
	configs "github.com/test-aa-utl/Spire/common/configs"
	"github.com/test-aa-utl/Spire/common/middleware"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/services/file/internal/handler"
)

// SetupFileRouter 创建文件服务的 Gin 引擎。
func SetupFileRouter() *gin.Engine {
	r := gin.New()

	r.Use(logger.GinLogger())
	r.Use(logger.GinRecovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// 静态文件服务 — 上传的视频可通过 /uploads 路径访问
	r.Static("/uploads", configs.AppConfig.Upload.Dir)

	videoHandler := handler.NewVideoHandler()

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 视频相关操作（需认证）
		video := api.Group("/video")
		video.Use(middleware.AuthMiddleware())
		{
			video.POST("/upoload", videoHandler.Upoload)
		}
	}

	return r
}
