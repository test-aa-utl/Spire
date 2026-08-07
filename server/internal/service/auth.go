package service

import (
	"errors"
	"time"

	config "github.com/test-aa-utl/Spire/internal/configs"
	dto "github.com/test-aa-utl/Spire/internal/dtos"
	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/internal/repository"
	"github.com/test-aa-utl/Spire/internal/utils"
	"github.com/test-aa-utl/Spire/pkg/database"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
	}
}

// Register 注册
func (s *AuthService) Register(req *dto.RegisterRequest) (*model.User, error) {
	// 检查用户名是否已存在
	existingUser, _ := s.userRepo.FindByUsername(req.Username)
	if existingUser != nil {
		return nil, errors.New("username already exists")
	}

	// 检查邮箱是否已存在
	existingEmail, _ := s.userRepo.FindByEmail(req.Email)
	if existingEmail != nil {
		return nil, errors.New("email already exists")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "user",
		Status:   1,
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login 登录
func (s *AuthService) Login(req *dto.LoginRequest) (*dto.TokenResponse, error) {
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 检查用户状态
	if user.Status == 0 {
		return nil, errors.New("user is disabled")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// 生成 tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Username, user.Role, utils.AccessToken)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateToken(user.ID, user.Username, user.Role, utils.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 存储 refresh token 到 Redis
	refreshExpire := time.Duration(config.AppConfig.JWT.RefreshExpire) * time.Hour
	err = database.StoreRefreshToken(user.ID, refreshToken, refreshExpire)
	if err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    config.AppConfig.JWT.AccessExpire * 60,
	}, nil
}

// RefreshToken 刷新 token
func (s *AuthService) RefreshToken(refreshToken string) (*dto.TokenResponse, error) {
	// 解析 refresh token
	claims, err := utils.ParseToken(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	// 从 Redis 获取存储的 refresh token
	storedToken, err := database.GetRefreshToken(claims.UserID)
	if err != nil || storedToken != refreshToken {
		return nil, errors.New("invalid refresh token")
	}

	// 获取用户信息
	user, err := s.userRepo.FindByID(claims.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.Status == 0 {
		return nil, errors.New("user is disabled")
	}

	// 生成新的 tokens
	newAccessToken, err := utils.GenerateToken(user.ID, user.Username, user.Role, utils.AccessToken)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := utils.GenerateToken(user.ID, user.Username, user.Role, utils.RefreshToken)
	if err != nil {
		return nil, err
	}

	// 更新 Redis 中的 refresh token
	refreshExpire := time.Duration(config.AppConfig.JWT.RefreshExpire) * time.Hour
	err = database.StoreRefreshToken(user.ID, newRefreshToken, refreshExpire)
	if err != nil {
		return nil, err
	}

	return &dto.TokenResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    config.AppConfig.JWT.AccessExpire * 60,
	}, nil
}

// Logout 登出
func (s *AuthService) Logout(userID uint) error {
	return database.DeleteRefreshToken(userID)
}

// GetUserInfo 获取用户信息
func (s *AuthService) GetUserInfo(userID uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return &dto.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
	}, nil
}
