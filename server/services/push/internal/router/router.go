package router

import (
	"github.com/gin-gonic/gin"
	"github.com/test-aa-utl/Spire/common/middleware"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/services/push/internal/handler"
)

// SetupPushRouter 创建推送服务的 Gin 引擎。
func SetupPushRouter() *gin.Engine {
	r := gin.New()

	r.Use(logger.GinLogger())
	r.Use(logger.GinRecovery())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	feedHandler := handler.NewFeedHandler()

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 首页推送（公开）
		feed := api.Group("/feed")
		feed.POST("/hot", feedHandler.Hot)
	}

	return r
}
