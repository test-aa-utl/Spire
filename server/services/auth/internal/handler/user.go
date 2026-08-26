package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/common/utils"
	"github.com/test-aa-utl/Spire/services/auth/internal/service"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// @Summary 获取个人信息
// @Description 获取当前用户信息
// @Tags 用户
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		logger.Warn("获取个人信息缺少 user_id")
		utils.Error(c, utils.UnauthorizedCode, "unauthorized")
		return
	}

	user, err := h.userService.GetProfile(userID.(uint))
	if err != nil {
		logger.Warn("获取个人信息失败", "user_id", userID, "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	utils.Success(c, user)
}
