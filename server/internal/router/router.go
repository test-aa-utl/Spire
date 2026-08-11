package router

import (
	"net/http"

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

	r.GET("/swagger/*any", customSwaggerHandler())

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

// customSwaggerHandler 自定义 Swagger UI handler
// 在标准 Swagger UI 的基础上添加 requestInterceptor，自动为 JWT token 添加 "Bearer " 前缀
// 用户只需输入裸 token，Swagger 会自动补齐 Authorization header
func customSwaggerHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// index.html：使用自定义模板，带 requestInterceptor 自动加 Bearer
		if c.Request.URL.Path == "/swagger/index.html" ||
			c.Request.URL.Path == "/swagger/" ||
			c.Request.URL.Path == "/swagger" {
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(http.StatusOK, swaggerIndexHTML)
			return
		}
		// 其他静态资源（doc.json、CSS、JS）用标准 handler
		ginSwagger.WrapHandler(swaggerFiles.Handler)(c)
	}
}

const swaggerIndexHTML = `<!-- HTML for static distribution bundle build -->
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Swagger UI — Spire API</title>
  <link href="https://fonts.googleapis.com/css?family=Open+Sans:400,700|Source+Code+Pro:300,600|Titillium+Web:400,600,700" rel="stylesheet">
  <link rel="stylesheet" type="text/css" href="./swagger-ui.css" >
  <link rel="icon" type="image/png" href="./favicon-32x32.png" sizes="32x32" />
  <link rel="icon" type="image/png" href="./favicon-16x16.png" sizes="16x16" />
  <style>
    html
    {
        box-sizing: border-box;
        overflow: -moz-scrollbars-vertical;
        overflow-y: scroll;
    }
    *,
    *:before,
    *:after
    {
        box-sizing: inherit;
    }
    body {
      margin:0;
      background: #fafafa;
    }
  </style>
</head>
<body>

<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" style="position:absolute;width:0;height:0">
  <defs>
    <symbol viewBox="0 0 20 20" id="unlocked">
          <path d="M15.8 8H14V5.6C14 2.703 12.665 1 10 1 7.334 1 6 2.703 6 5.6V6h2v-.801C6 3.754 8.797 3 10 3c1.203 0 2 .754 2 2.199V8H4c-.553 0-1 .646-1 1.199V17c0 .549.428 1.139.951 1.307l1.197.387C5.672 18.861 6.55 19 7.1 19h5.8c.549 0 1.428-.139 1.951-.307l1.196-.387c.524-.167.953-.757.953-1.306V9.199C17 8.646 16.352 8 15.8 8z"></path>
    </symbol>
    <symbol viewBox="0 0 20 20" id="locked">
      <path d="M15.8 8H14V5.6C14 2.703 12.665 1 10 1 7.334 1 6 2.703 6 5.6V8H4c-.553 0-1 .646-1 1.199V17c0 .549.428 1.139.951 1.307l1.197.387C5.672 18.861 6.55 19 7.1 19h5.8c.549 0 1.428-.139 1.951-.307l1.196-.387c.524-.167.953-.757.953-1.306V9.199C17 8.646 16.352 8 15.8 8zM12 8H8V5.199C8 3.754 8.797 3 10 3c1.203 0 2 .754 2 2.199V8z"/>
    </symbol>
    <symbol viewBox="0 0 20 20" id="close">
      <path d="M14.348 14.849c-.469.469-1.229.469-1.697 0L10 11.819l-2.651 3.029c-.469.469-1.229.469-1.697 0-.469-.469-.469-1.229 0-1.697l2.758-3.15-2.759-3.152c-.469-.469-.469-1.228 0-1.697.469-.469 1.228-.469 1.697 0L10 8.183l2.651-3.031c.469-.469 1.228-.469 1.697 0 .469.469.469 1.229 0 1.697l-2.758 3.152 2.758 3.15c.469.469.469 1.229 0 1.698z"/>
    </symbol>
    <symbol viewBox="0 0 20 20" id="large-arrow">
      <path d="M13.25 10L6.109 2.58c-.268-.27-.268-.707 0-.979.268-.27.701-.27.969 0l7.83 7.908c.268.271.268.709 0 .979l-7.83 7.908c-.268.271-.701.27-.969 0-.268-.269-.268-.707 0-.979L13.25 10z"/>
    </symbol>
    <symbol viewBox="0 0 20 20" id="large-arrow-down">
      <path d="M17.418 6.109c.272-.268.709-.268.979 0s.271.701 0 .969l-7.908 7.83c-.27.268-.707.268-.979 0l-7.908-7.83c-.27-.268-.27-.701 0-.969.271-.268.709-.268.979 0L10 13.25l7.418-7.141z"/>
    </symbol>
    <symbol viewBox="0 0 24 24" id="jump-to">
      <path d="M19 7v4H5.83l3.58-3.59L8 6l-6 6 6 6 1.41-1.41L5.83 13H21V7z"/>
    </symbol>
    <symbol viewBox="0 0 24 24" id="expand">
      <path d="M10 18h4v-2h-4v2zM3 6v2h18V6H3zm3 7h12v-2H6v2z"/>
    </symbol>
  </defs>
</svg>

<div id="swagger-ui"></div>

<script src="./swagger-ui-bundle.js"> </script>
<script src="./swagger-ui-standalone-preset.js"> </script>
<script>
window.onload = function() {
  const ui = SwaggerUIBundle({
    url: "doc.json",
    dom_id: '#swagger-ui',
    validatorUrl: null,
    presets: [
      SwaggerUIBundle.presets.apis,
      SwaggerUIStandalonePreset
    ],
    plugins: [
      SwaggerUIBundle.plugins.DownloadUrl
    ],
    layout: "StandaloneLayout",
    deepLinking: true,
    requestInterceptor: function(req) {
      // 自动添加 Bearer 前缀：如果用户只输入了裸 token，自动补齐 "Bearer "
      if (req.headers && req.headers.Authorization) {
        var val = req.headers.Authorization.trim();
        if (val && val.toLowerCase().indexOf('bearer ') !== 0) {
          req.headers.Authorization = 'Bearer ' + val;
        }
      }
      return req;
    }
  });
  window.ui = ui;
}
</script>
</body>
</html>
`
