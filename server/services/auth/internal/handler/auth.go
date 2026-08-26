package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/test-aa-utl/Spire/common/dtos"
	"github.com/test-aa-utl/Spire/common/pkg/logger"
	"github.com/test-aa-utl/Spire/common/utils"
	"github.com/test-aa-utl/Spire/services/auth/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: service.NewAuthService(),
	}
}

// @Summary 用户注册
// @Description 创建新用户
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body object{username=string,email=string,password=string} true "注册信息"
// @Success 200 {object} map[string]interface{}
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dtos.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("注册请求参数无效", "error", err)
		utils.Error(c, utils.InvalidParamsCode, err.Error())
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		logger.Warn("注册失败", "username", req.Username, "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	logger.Info("用户注册成功", "user_id", user.ID, "username", user.Username)
	utils.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

// @Summary 用户登录
// @Description 用户登录获取 token
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body object{username=string,password=string} true "登录信息"
// @Success 200 {object} map[string]interface{}
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dtos.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("登录请求参数无效", "error", err)
		utils.Error(c, utils.InvalidParamsCode, err.Error())
		return
	}

	tokenResp, err := h.authService.Login(&req)
	if err != nil {
		logger.Warn("登录失败", "username", req.Username, "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	logger.Info("用户登录成功", "username", req.Username)
	utils.Success(c, tokenResp)
}

// @Summary 刷新 token
// @Description 使用 refresh token 获取新 token
// @Tags 认证
// @Accept json
// @Produce json
// @Param body body object{refresh_token=string} true "刷新令牌"
// @Success 200 {object} map[string]interface{}
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dtos.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warn("刷新令牌请求参数无效", "error", err)
		utils.Error(c, utils.InvalidParamsCode, err.Error())
		return
	}

	tokenResp, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		logger.Warn("刷新令牌失败", "error", err)
		utils.Error(c, utils.UnauthorizedCode, err.Error())
		return
	}

	logger.Info("令牌刷新成功")
	utils.Success(c, tokenResp)
}

// @Summary 用户登出
// @Description 用户登出
// @Tags 认证
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		logger.Warn("登出请求缺少 user_id")
		utils.Error(c, utils.UnauthorizedCode, "unauthorized")
		return
	}

	err := h.authService.Logout(userID.(uint))
	if err != nil {
		logger.Error("登出失败", "user_id", userID, "error", err)
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	logger.Info("用户登出成功", "user_id", userID)
	utils.Success(c, gin.H{"message": "登出成功！"})
}

// GetUserInfo 获取用户信息
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.Error(c, utils.UnauthorizedCode, "unauthorized")
		return
	}

	user, err := h.authService.GetUserInfo(userID.(uint))
	if err != nil {
		utils.Error(c, utils.ErrorCode, err.Error())
		return
	}

	utils.Success(c, user)
}
