package router

import (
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

	// 健康检查
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })

	// 初始化 handlers
	authHandler := handler.NewAuthHandler()
	userHandler := handler.NewUserHandler()

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 公开路由（无需认证）
		setupPublicRoutes(api, authHandler)

		// 需要认证的路由
		setupProtectedRoutes(api, authHandler, userHandler)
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
