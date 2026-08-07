package middleware

import (
	"strings"

	"github.com/test-aa-utl/Spire/internal/utils"
	"github.com/test-aa-utl/Spire/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Warn("请求缺少 Authorization header", "path", c.Request.URL.Path)
			utils.Error(c, utils.UnauthorizedCode, "missing authorization header")
			c.Abort()
			return
		}

		// Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Warn("Authorization header 格式错误", "path", c.Request.URL.Path)
			utils.Error(c, utils.UnauthorizedCode, "invalid authorization header format")
			c.Abort()
			return
		}

		token := parts[1]

		// 检查 token 是否在黑名单(后期可加，现暂未实现)

		claims, err := utils.ParseToken(token)
		if err != nil {
			// 判断是否是过期错误
			if strings.Contains(err.Error(), "expired") {
				logger.Warn("token 已过期", "path", c.Request.URL.Path)
				utils.Error(c, utils.TokenExpiredCode, "token expired")
			} else {
				logger.Warn("token 无效", "error", err, "path", c.Request.URL.Path)
				utils.Error(c, utils.UnauthorizedCode, "invalid token")
			}
			c.Abort()
			return
		}

		// 存储用户信息到上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)

		c.Next()
	}
}

// RoleMiddleware 角色权限中间件
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			logger.Warn("角色权限拒绝：上下文中无 role", "path", c.Request.URL.Path)
			utils.Error(c, utils.ForbiddenCode, "permission denied")
			c.Abort()
			return
		}

		roleStr := role.(string)
		for _, allowed := range allowedRoles {
			if roleStr == allowed {
				c.Next()
				return
			}
		}

		logger.Warn("角色权限不足", "role", roleStr, "required", allowedRoles, "path", c.Request.URL.Path)
		utils.Error(c, utils.ForbiddenCode, "permission denied")
		c.Abort()
	}
}
