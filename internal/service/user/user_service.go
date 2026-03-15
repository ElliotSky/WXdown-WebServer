package user

import (
	"errors"
	"wxdown-webserver-v3/internal/model"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/pkg/auth"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound      = errors.New("用户不存在")
	ErrInvalidPassword   = errors.New("密码错误")
	ErrUserAlreadyExists = errors.New("用户已存在")
)

// UserService 用户服务
type UserService struct {
	userRepo *repository.UserRepository
	jwtMgr   *auth.JWTManager
}

// NewUserService 创建用户服务
func NewUserService(userRepo *repository.UserRepository, jwtMgr *auth.JWTManager) *UserService {
	return &UserService{
		userRepo: userRepo,
		jwtMgr:   jwtMgr,
	}
}

// Login 用户登录
func (s *UserService) Login(username, password string) (string, string, *model.User, error) {
	// 获取用户
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", nil, ErrUserNotFound
		}
		return "", "", nil, err
	}

	// 验证密码
	if !auth.CheckPassword(password, user.PasswordHash) {
		return "", "", nil, ErrInvalidPassword
	}

	// 生成token
	token, err := s.jwtMgr.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return "", "", nil, err
	}

	refreshToken, err := s.jwtMgr.GenerateRefreshToken(user.ID, user.Username, user.Role)
	if err != nil {
		return "", "", nil, err
	}

	return token, refreshToken, user, nil
}

// Register 用户注册
func (s *UserService) Register(username, password, email string) (*model.User, error) {
	// 检查用户是否已存在
	if s.userRepo.Exists(username) {
		return nil, ErrUserAlreadyExists
	}

	// 加密密码
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := &model.User{
		Username:     username,
		PasswordHash: passwordHash,
		Email:        email,
		Role:         "user",
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(userID uint) (*model.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// RefreshToken 刷新token
func (s *UserService) RefreshToken(refreshToken string) (string, string, error) {
	// 验证refresh token
	claims, err := s.jwtMgr.ValidateToken(refreshToken)
	if err != nil {
		return "", "", err
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(claims.UserID)
	if err != nil {
		return "", "", ErrUserNotFound
	}

	// 生成新token
	newToken, err := s.jwtMgr.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := s.jwtMgr.GenerateRefreshToken(user.ID, user.Username, user.Role)
	if err != nil {
		return "", "", err
	}

	return newToken, newRefreshToken, nil
}

// CreateUser 创建用户（管理员功能）
func (s *UserService) CreateUser(username, password, email, role string) (*model.User, error) {
	// 检查用户是否已存在
	if s.userRepo.Exists(username) {
		return nil, ErrUserAlreadyExists
	}

	// 加密密码
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// 验证角色
	if role != "user" && role != "admin" {
		role = "user"
	}

	// 创建用户
	user := &model.User{
		Username:     username,
		PasswordHash: passwordHash,
		Email:        email,
		Role:         role,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUser 更新用户信息（管理员功能）
func (s *UserService) UpdateUser(userID uint, email, role string) (*model.User, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// 更新字段
	if email != "" {
		user.Email = email
	}
	if role != "" && (role == "user" || role == "admin") {
		user.Role = role
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// ResetPassword 重置用户密码（管理员功能）
func (s *UserService) ResetPassword(userID uint, newPassword string) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	// 加密新密码
	passwordHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = passwordHash
	return s.userRepo.Update(user)
}

// DeleteUser 删除用户（管理员功能）
func (s *UserService) DeleteUser(userID uint) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return s.userRepo.Delete(user.ID)
}

// ListUsers 获取用户列表（管理员功能）
func (s *UserService) ListUsers(page, pageSize int) ([]model.User, int64, error) {
	return s.userRepo.List(page, pageSize)
}

