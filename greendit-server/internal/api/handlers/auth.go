// Package handlers 包含认证相关的HTTP请求处理器
// 认证处理器负责处理User注册、登录、获取个人信息等认证相关操作
package handlers

import (
	"errors"
	"net/http"
	"time"

	appauth "greendit-server/internal/app/auth"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"greendit-server/internal/infra/auth"
	"greendit-server/internal/infra/config"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器结构体
type AuthHandler struct {
	service appauth.Service
	cfg     *config.Config
}

// NewAuthHandler 创建新的认证处理器实例
func NewAuthHandler(service appauth.Service, cfg *config.Config) *AuthHandler {
	return &AuthHandler{service: service, cfg: cfg}
}

// requireService 检查认证服务是否可用，不可用时向客户端返回错误响应
func (h *AuthHandler) requireService(c *gin.Context) appauth.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Auth service unavailable"), "Auth service unavailable")
		return nil
	}
	return h.service
}

// Register 用户注册
// @Summary 用户注册
// @Description 注册一个新用户并自动登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "注册请求信息"
// @Success 201 {object} dto.APIResponse "注册成功并返回Token"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.RegisterRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	input := domainuser.RegisterInput{
		Username:   req.Username,
		Email:      req.Email,
		Password:   req.Password,
		Age:        req.Age,
		Gender:     &req.Gender,
		Address:    &req.Address,
		Birthday:   req.Birthday,
		Website:    &req.Website,
		Occupation: &req.Occupation,
		Interests:  &req.Interests,
	}
	user, err := svc.Register(ctx, input)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Registration failed")
		return
	}

	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, []byte(h.cfg.JWT.Secret), h.cfg.JWT.AccessTokenExpireHours, h.cfg.JWT.RefreshTokenExpireDays)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("Failed to generate token", err), "Failed to generate token")
		return
	}

	expiresAt := time.Now().AddDate(0, 0, h.cfg.JWT.RefreshTokenExpireDays)
	if err := svc.StoreRefreshToken(ctx, user.ID, tokenPair.RefreshToken, expiresAt); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("Failed to store refresh token", err), "Failed to store refresh token")
		return
	}

	dto.SendResponse(c, http.StatusCreated, "Registration successful", dto.AuthResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		User:         h.toUserDTO(*user, &user.ID),
	})
}

// Login 用户登录
// @Summary 用户登录
// @Description 使用用户名/邮箱和密码进行登录
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "登录请求"
// @Success 200 {object} dto.APIResponse "登录成功返回Token"
// @Failure 401 {object} dto.APIResponse "用户名或密码错误"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.LoginRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	input := domainuser.LoginInput{
		Username: req.Username,
		Password: req.Password,
	}
	user, err := svc.Login(ctx, input)
	if err != nil {
		var serviceErr *errx.ServiceError
		if errors.As(err, &serviceErr) {
			if serviceErr.Code == errx.ErrCodeNotFound || serviceErr.Code == errx.ErrCodeUnauthorized {
				dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("用户名或密码错误"), "用户名或密码错误")
			} else {
				dto.SendServiceErrorResponse(c, err, "登录失败")
			}
		} else {
			dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("登录失败", err), "登录失败")
		}
		return
	}

	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, []byte(h.cfg.JWT.Secret), h.cfg.JWT.AccessTokenExpireHours, h.cfg.JWT.RefreshTokenExpireDays)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("Failed to generate token", err), "Failed to generate token")
		return
	}

	expiresAt := time.Now().AddDate(0, 0, h.cfg.JWT.RefreshTokenExpireDays)
	if err := svc.StoreRefreshToken(ctx, user.ID, tokenPair.RefreshToken, expiresAt); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("Failed to store refresh token", err), "Failed to store refresh token")
		return
	}

	dto.SendSuccessResponse(c, dto.AuthResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		User:         h.toUserDTO(*user, &user.ID),
	})
}

// GetProfile 获取当前用户个人信息
// @Summary 获取当前用户资料
// @Description 获取登录用户自己的详细资料
// @Tags 认证
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "用户资料详情"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Router /auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	user, err := svc.GetProfile(ctx, userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get profile")
		return
	}

	dto.SendSuccessResponse(c, h.toUserDTO(*user, &user.ID))
}

// Logout 用户登出
// @Summary 用户登出
// @Description 撤销当前的访问令牌
// @Tags 认证
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "登出成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}

	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || len(authHeader) < 8 || authHeader[:7] != "Bearer " {
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("未提供有效的认证信息"), "未提供有效的认证信息")
		return
	}

	tokenStr := authHeader[7:]
	claims, err := auth.ValidateToken(tokenStr, []byte(h.cfg.JWT.Secret))
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("无效的令牌"), "无效的令牌")
		return
	}

	tokenHash := auth.HashToken(tokenStr)
	ctx := c.Request.Context()
	if err := svc.RevokeToken(ctx, tokenHash, claims.ExpiresAt.Time); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalErrorWithDetails("登出失败", err), "登出失败")
		return
	}

	dto.SendSuccessResponse(c, nil)
}

// RefreshToken 刷新访问令牌
// @Summary 刷新令牌
// @Description 使用有效 RefreshToken 换取新的 AccessToken 和 RefreshToken
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "刷新请求"
// @Success 200 {object} dto.APIResponse "返回新Token对"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "刷新令牌无效或已过期"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.RefreshTokenRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	tokenPair, err := svc.RefreshToken(ctx,
		req.RefreshToken,
		h.cfg.JWT.AccessTokenExpireHours,
		h.cfg.JWT.RefreshTokenExpireDays,
		[]byte(h.cfg.JWT.Secret),
	)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to refresh token")
		return
	}

	dto.SendSuccessResponse(c, dto.RefreshTokenResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	})
}

// toUserDTO 将领域用户模型转换为用户DTO，根据隐私设置和查看者身份过滤敏感字段
func (h *AuthHandler) toUserDTO(user domainuser.Profile, viewerID *uint) dto.UserDTO {
	isOwner := viewerID != nil && *viewerID == user.ID

	userDTO := dto.UserDTO{
		ID:             user.ID,
		Username:       user.Username,
		Avatar:         user.Avatar,
		Karma:          user.Karma,
		FollowersCount: user.FollowersCount,
		FollowingCount: user.FollowingCount,
	}

	if isOwner || user.PrivacySettings.ShowEmail {
		userDTO.Email = user.Email
	}
	if isOwner || user.PrivacySettings.ShowBio {
		userDTO.Bio = user.Bio
	}
	if isOwner || user.PrivacySettings.ShowOnlineStatus {
		userDTO.OnlineStatus = user.OnlineStatus
	}
	if isOwner || user.PrivacySettings.ShowCreatedAt {
		createdAt := user.CreatedAt
		userDTO.CreatedAt = &createdAt
	}

	if isOwner || user.PrivacySettings.ShowAge {
		userDTO.Age = user.Age
	}
	if isOwner || user.PrivacySettings.ShowGender {
		userDTO.Gender = user.Gender
	}
	if isOwner || user.PrivacySettings.ShowAddress {
		userDTO.Address = user.Address
	}
	if isOwner || user.PrivacySettings.ShowBirthday {
		userDTO.Birthday = user.Birthday
	}
	if isOwner || user.PrivacySettings.ShowWebsite {
		userDTO.Website = user.Website
	}
	if isOwner || user.PrivacySettings.ShowOccupation {
		userDTO.Occupation = user.Occupation
	}
	if isOwner || user.PrivacySettings.ShowInterests {
		userDTO.Interests = user.Interests
	}

	if isOwner {
		privacy := user.PrivacySettings
		userDTO.PrivacySettings = &privacy
	}

	return userDTO
}
