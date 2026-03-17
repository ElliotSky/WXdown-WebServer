package handlers

import (
	"net/http"
	"strconv"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/response"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/service/user"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户管理处理器
type UserHandler struct {
	userService           *user.UserService
	passwordResetRepo    *repository.PasswordResetRequestRepository
}

// NewUserHandler 创建用户管理处理器
func NewUserHandler(userService *user.UserService, passwordResetRepo *repository.PasswordResetRequestRepository) *UserHandler {
	return &UserHandler{
		userService:        userService,
		passwordResetRepo:  passwordResetRepo,
	}
}

// CreateUserRequest 创建用户请求
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Role     string `json:"role"` // user, admin
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"` // user, admin
}

// ResetPasswordRequest 重置密码请求
type ResetPasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

// GetUsers 获取用户列表
func (h *UserHandler) GetUsers(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	users, total, err := h.userService.ListUsers(page, pageSize)
	if err != nil {
		l.Error("admin_user_list_failed", "operator_id", operatorID, "page", page, "page_size", pageSize, "err", err)
		response.Error(c, http.StatusInternalServerError, "获取用户列表失败", "admin_user_list_failed", err, "operator_id", operatorID, "page", page, "page_size", pageSize)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":      users,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// CreateUser 创建用户
func (h *UserHandler) CreateUser(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Warn("admin_user_create_bad_request", "operator_id", operatorID, "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "admin_user_create_bad_request", err, "operator_id", operatorID)
		return
	}

	// 验证用户名和密码
	if len(req.Username) < 3 || len(req.Username) > 32 {
		l.Warn("admin_user_create_invalid_username", "operator_id", operatorID, "username", req.Username)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "用户名长度需在3-32字符之间",
		})
		return
	}
	if len(req.Password) < 6 {
		// 不记录密码
		l.Warn("admin_user_create_invalid_password", "operator_id", operatorID, "username", req.Username)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "密码长度至少6位",
		})
		return
	}

	// 验证角色
	if req.Role != "" && req.Role != "user" && req.Role != "admin" {
		l.Warn("admin_user_create_invalid_role", "operator_id", operatorID, "username", req.Username, "role", req.Role)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "角色必须是 user 或 admin",
		})
		return
	}

	// 默认角色为user
	if req.Role == "" {
		req.Role = "user"
	}

	newUser, err := h.userService.CreateUser(req.Username, req.Password, req.Email, req.Role)
	if err != nil {
		if err == user.ErrUserAlreadyExists {
			l.Warn("admin_user_create_conflict", "operator_id", operatorID, "username", req.Username)
			c.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "用户名已被占用",
			})
			return
		}
		l.Error("admin_user_create_failed", "operator_id", operatorID, "username", req.Username, "role", req.Role, "err", err)
		response.Error(c, http.StatusInternalServerError, "创建用户失败", "admin_user_create_failed", err, "operator_id", operatorID, "username", req.Username, "role", req.Role)
		return
	}

	l.Info("admin_user_create_success", "operator_id", operatorID, "user_id", newUser.ID, "username", newUser.Username, "role", newUser.Role)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"id":       newUser.ID,
			"username": newUser.Username,
			"email":    newUser.Email,
			"role":     newUser.Role,
		},
	})
}

// UpdateUser 更新用户
func (h *UserHandler) UpdateUser(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		l.Warn("admin_user_update_bad_id", "operator_id", operatorID, "id", userIDStr, "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Warn("admin_user_update_bad_request", "operator_id", operatorID, "user_id", userID, "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "admin_user_update_bad_request", err, "operator_id", operatorID, "user_id", userID)
		return
	}

	// 验证角色
	if req.Role != "" && req.Role != "user" && req.Role != "admin" {
		l.Warn("admin_user_update_invalid_role", "operator_id", operatorID, "user_id", userID, "role", req.Role)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "角色必须是 user 或 admin",
		})
		return
	}

	updatedUser, err := h.userService.UpdateUser(uint(userID), req.Email, req.Role)
	if err != nil {
		if err == user.ErrUserNotFound {
			l.Warn("admin_user_update_not_found", "operator_id", operatorID, "user_id", userID)
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "用户不存在",
			})
			return
		}
		l.Error("admin_user_update_failed", "operator_id", operatorID, "user_id", userID, "err", err)
		response.Error(c, http.StatusInternalServerError, "更新用户失败", "admin_user_update_failed", err, "operator_id", operatorID, "user_id", userID)
		return
	}

	l.Info("admin_user_update_success", "operator_id", operatorID, "user_id", updatedUser.ID, "role", updatedUser.Role)
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"id":       updatedUser.ID,
			"username": updatedUser.Username,
			"email":    updatedUser.Email,
			"role":     updatedUser.Role,
		},
	})
}

// ResetPassword 重置用户密码
func (h *UserHandler) ResetPassword(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		l.Warn("admin_user_reset_password_bad_id", "operator_id", operatorID, "id", userIDStr, "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		l.Warn("admin_user_reset_password_bad_request", "operator_id", operatorID, "user_id", userID, "err", err)
		response.Error(c, http.StatusBadRequest, "请求参数错误", "admin_user_reset_password_bad_request", err, "operator_id", operatorID, "user_id", userID)
		return
	}

	if len(req.Password) < 6 {
		l.Warn("admin_user_reset_password_invalid", "operator_id", operatorID, "user_id", userID)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "密码长度至少6位",
		})
		return
	}

	if err := h.userService.ResetPassword(uint(userID), req.Password); err != nil {
		if err == user.ErrUserNotFound {
			l.Warn("admin_user_reset_password_not_found", "operator_id", operatorID, "user_id", userID)
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "用户不存在",
			})
			return
		}
		l.Error("admin_user_reset_password_failed", "operator_id", operatorID, "user_id", userID, "err", err)
		response.Error(c, http.StatusInternalServerError, "重置密码失败", "admin_user_reset_password_failed", err, "operator_id", operatorID, "user_id", userID)
		return
	}

	l.Info("admin_user_reset_password_success", "operator_id", operatorID, "user_id", userID)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "密码重置成功",
	})
}

// DeleteUser 删除用户
func (h *UserHandler) DeleteUser(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		l.Warn("admin_user_delete_bad_id", "operator_id", operatorID, "id", userIDStr, "err", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的用户ID",
		})
		return
	}

	// 获取当前登录用户ID，防止删除自己
	currentUserID := middleware.GetUserID(c)
	if uint(userID) == currentUserID {
		l.Warn("admin_user_delete_self_blocked", "operator_id", operatorID, "user_id", userID)
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "不能删除自己的账号",
		})
		return
	}

	if err := h.userService.DeleteUser(uint(userID)); err != nil {
		if err == user.ErrUserNotFound {
			l.Warn("admin_user_delete_not_found", "operator_id", operatorID, "user_id", userID)
			c.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "用户不存在",
			})
			return
		}
		l.Error("admin_user_delete_failed", "operator_id", operatorID, "user_id", userID, "err", err)
		response.Error(c, http.StatusInternalServerError, "删除用户失败", "admin_user_delete_failed", err, "operator_id", operatorID, "user_id", userID)
		return
	}

	l.Info("admin_user_delete_success", "operator_id", operatorID, "user_id", userID)
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "删除成功",
	})
}

// GetPasswordResetRequests 获取忘记密码留言列表
func (h *UserHandler) GetPasswordResetRequests(c *gin.Context) {
	l := logger.L()
	if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
		l = l.With("rid", rid)
	}
	operatorID := middleware.GetUserID(c)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	requests, total, err := h.passwordResetRepo.GetAll(page, pageSize)
	if err != nil {
		l.Error("admin_password_reset_list_failed", "operator_id", operatorID, "page", page, "page_size", pageSize, "err", err)
		response.Error(c, http.StatusInternalServerError, "获取留言列表失败", "admin_password_reset_list_failed", err, "operator_id", operatorID, "page", page, "page_size", pageSize)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"list":      requests,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

