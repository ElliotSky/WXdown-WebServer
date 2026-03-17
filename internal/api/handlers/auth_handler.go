package handlers

import (
	"net/http"
	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/service/user"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService           *user.UserService
	passwordResetService  *user.PasswordResetService
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(userService *user.UserService, passwordResetService *user.PasswordResetService) *AuthHandler {
	return &AuthHandler{
		userService:          userService,
		passwordResetService: passwordResetService,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token        string      `json:"token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int         `json:"expires_in"`
	User         interface{} `json:"user"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ForgotPasswordRequest 找回密码留言请求
type ForgotPasswordRequest struct {
	Message string `json:"message" binding:"required"`
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("login_bad_request", "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "login_bad_request", err)
		return
	}

	token, refreshToken, userInfo, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		statusCode := http.StatusUnauthorized
		publicMsg := "登录失败"
		if err == user.ErrUserNotFound {
			statusCode = http.StatusNotFound
			publicMsg = "用户不存在"
		}
		// 不记录密码；仅记录用户名与结果，便于排障与审计
		l.Warn("login_failed", "username", req.Username, "status", statusCode, "err", err)
		response.Error(c, statusCode, publicMsg, "login_failed", err, "username", req.Username)
		return
	}

	l.Info("login_success", "user_id", userInfo.ID, "username", userInfo.Username, "role", userInfo.Role)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": LoginResponse{
			Token:        token,
			RefreshToken: refreshToken,
			ExpiresIn:    3600,
			User: gin.H{
				"id":       userInfo.ID,
				"username": userInfo.Username,
				"email":    userInfo.Email,
				"role":     userInfo.Role,
			},
		},
	})
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	cfg := config.GetConfig()
	if !cfg.Admin.AllowRegister {
		l.Warn("register_forbidden", "reason", "disabled")
		c.JSON(http.StatusForbidden, gin.H{
			"code":    403,
			"message": "当前未开放注册，请联系管理员",
		})
		return
	}

	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("register_bad_request", "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "register_bad_request", err)
		return
	}

	// 简单校验：用户名和密码长度
	if len(req.Username) < 3 || len(req.Username) > 32 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "用户名长度需在3-32字符之间",
		})
		return
	}
	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "密码长度至少6位",
		})
		return
	}

	// 调用服务层创建用户
	_, err := h.userService.Register(req.Username, req.Password, "")
	if err != nil {
		if err == user.ErrUserAlreadyExists {
			l.Warn("register_conflict", "username", req.Username)
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "用户名已被占用",
			})
			return
		}
		l.Error("register_failed", "username", req.Username, "err", err)
		response.Error(c, http.StatusInternalServerError, "注册失败", "register_failed", err, "username", req.Username)
		return
	}

	// 注册成功后自动登录，返回和 Login 相同的结构，前端无需特殊处理
	token, refreshToken, userInfo, err := h.userService.Login(req.Username, req.Password)
	if err != nil {
		l.Warn("register_autologin_failed", "username", req.Username, "err", err)
		// 理论上不应该失败，如果失败就只返回注册成功提示
		c.JSON(http.StatusOK, gin.H{
			"code":    200,
			"message": "注册成功，请重新登录",
		})
		return
	}

	l.Info("register_success", "user_id", userInfo.ID, "username", userInfo.Username)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": LoginResponse{
			Token:        token,
			RefreshToken: refreshToken,
			ExpiresIn:    cfg.JWT.ExpiresIn,
			User: gin.H{
				"id":       userInfo.ID,
				"username": userInfo.Username,
				"email":    userInfo.Email,
				"role":     userInfo.Role,
			},
		},
	})
}

// ForgotPassword 留言给管理员
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("forgot_password_bad_request", "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "forgot_password_bad_request", err)
		return
	}

	// 限制 100 字以内（按 rune 计数）
	if len([]rune(req.Message)) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "留言不能为空",
		})
		return
	}
	if len([]rune(req.Message)) > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "留言内容不能超过100字",
		})
		return
	}

	// 未登录用户也可以留言，此时 userID=0，username 使用占位
	userID := middleware.GetUserID(c)
	username := "guest"
	if userID != 0 {
		if u, err := h.userService.GetUserInfo(userID); err == nil {
			username = u.Username
		}
	}

	if err := h.passwordResetService.CreateRequest(userID, username, req.Message); err != nil {
		l.Error("forgot_password_create_failed", "user_id", userID, "username", username, "err", err)
		response.Error(c, http.StatusInternalServerError, "提交失败", "forgot_password_create_failed", err, "user_id", userID, "username", username)
		return
	}

	l.Info("forgot_password_submitted", "user_id", userID, "username", username)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "留言已提交，管理员将根据您提供的信息进行处理",
	})
}

// RefreshTokenRequest 刷新token请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// RefreshToken 刷新token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Debug("refresh_token_bad_request", "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "refresh_token_bad_request", err)
		return
	}

	token, refreshToken, err := h.userService.RefreshToken(req.RefreshToken)
	if err != nil {
		l.Warn("refresh_token_failed", "err", err)
		response.Error(c, http.StatusUnauthorized, "无效的refresh token", "refresh_token_failed", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"token":         token,
			"refresh_token": refreshToken,
			"expires_in":    3600,
		},
	})
}

// GetUserInfo 获取当前用户信息
func (h *AuthHandler) GetUserInfo(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}

	userID := middleware.GetUserID(c)
	if userID == 0 {
		l.Warn("get_userinfo_unauthorized")
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未认证",
		})
		return
	}

	userInfo, err := h.userService.GetUserInfo(userID)
	if err != nil {
		l.Warn("get_userinfo_failed", "user_id", userID, "err", err)
		response.Error(c, http.StatusNotFound, "用户不存在", "get_userinfo_failed", err, "user_id", userID)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"id":       userInfo.ID,
			"username": userInfo.Username,
			"email":    userInfo.Email,
			"role":     userInfo.Role,
		},
	})
}

