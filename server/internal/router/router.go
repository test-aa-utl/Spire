package router

import (
	config "github.com/test-aa-utl/Spire/internal/configs"
	"github.com/test-aa-utl/Spire/internal/handler"
	"github.com/test-aa-utl/Spire/internal/middleware"
	"github.com/test-aa-utl/Spire/pkg/logger"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/test-aa-utl/Spire/docs"
)

// @title API
// @version 1.0
// @description 后端服务
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description 输入 "Bearer " + JWT token
func SetupRouter() *gin.Engine {
	r := gin.New()

	// 使用 slog 日志和恢复中间件
	r.Use(logger.GinLogger())
	r.Use(logger.GinRecovery())
	r.Use(middleware.CORS())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 静态文件服务 — 上传的视频可通过 /uploads 路径访问
	r.Static("/uploads", config.AppConfig.Upload.Dir)

	// 健康检查
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// 初始化 handlers
	authHandler := handler.NewAuthHandler()
	userHandler := handler.NewUserHandler()
	videoHandler := handler.NewVideoHandler()
	feedHandler := handler.NewFeedHandler()

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 公开路由（无需认证）
		setupPublicRoutes(api, authHandler)

		// 需要认证的路由
		setupProtectedRoutes(api, authHandler, userHandler)

		setupVideoRoutes(api, videoHandler, feedHandler)
	}

	return r
}

// setupPublicRoutes 设置公开路由
func setupPublicRoutes(api *gin.RouterGroup, authHandler *handler.AuthHandler) {
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}
}

// setupProtectedRoutes 设置需要认证的路由
func setupProtectedRoutes(api *gin.RouterGroup, authHandler *handler.AuthHandler, userHandler *handler.UserHandler) {
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", userHandler.GetProfile)
		protected.POST("/logout", authHandler.Logout)
	}
}

// setupVideoRoutes 设置视频相关路由
func setupVideoRoutes(api *gin.RouterGroup, videoHandler *handler.VideoHandler, feedHandler *handler.FeedHandler) {
	// 首页推送（公开）
	feed := api.Group("/feed")
	feed.POST("/hot", feedHandler.Hot)

	// 视频相关操作（需认证）
	video := api.Group("/video")
	video.Use(middleware.AuthMiddleware())
	{
		video.POST("/upoload", videoHandler.Upoload)
	}
}
