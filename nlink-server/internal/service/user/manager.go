package user

import (
	"context"
	"fmt"
	"time"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
)

// Manager defines the interface for user management operations.
// Manager 定义了用户管理操作的接口。
type Manager interface {
	// CreateUser registers a new user.
	// CreateUser 注册一个新用户。
	CreateUser(ctx context.Context, email, password, nickname string) (*domain.User, error)
	// GetUserByID retrieves a user by ID.
	// GetUserByID 根据ID检索用户。
	GetUserByID(ctx context.Context, id int64) (*domain.User, error)
	// GetUserByCode retrieves a user by code.
	// GetUserByCode 根据Code检索用户。
	GetUserByCode(ctx context.Context, code string) (*domain.User, error)
	// GetUserByEmail retrieves a user by email.
	// GetUserByEmail 根据邮箱检索用户。
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	// UpdateUser updates user information.
	// UpdateUser 更新用户信息。
	UpdateUser(ctx context.Context, user *domain.User) error
	// DeleteUser deletes a user.
	// DeleteUser 删除一个用户。
	DeleteUser(ctx context.Context, id int64) error
	// ListUsers returns a paginated list of users.
	// ListUsers 返回分页的用户列表。
	ListUsers(ctx context.Context, offset, limit int) ([]*domain.User, error)
}

// userManager is the concrete implementation of Manager.
// userManager 是 Manager 的具体实现。
type userManager struct {
	userRepo repository.UserRepository
	cache    *cache.Cache
	config   config.UserConfig
	logger   *zap.Logger
}

// NewManager creates a new user Manager.
// NewManager 创建一个新的用户管理器。
func NewManager(userRepo repository.UserRepository, c *cache.Cache, cfg config.UserConfig, logger *zap.Logger) Manager {
	return &userManager{
		userRepo: userRepo,
		cache:    c,
		config:   cfg,
		logger:   logger.Named("user-manager"),
	}
}

func (m *userManager) CreateUser(ctx context.Context, email, password, nickname string) (*domain.User, error) {
	// Check if email already exists.
	// 检查邮箱是否已存在。
	existing, err := m.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("check existing user: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("email already registered: %s", email)
	}

	// Hash password.
	// 对密码进行哈希处理。
	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: hash,
		Nickname:     nickname,
		Status:       domain.UserStatusActive,
	}

	// Insert into database.
	// 插入数据库。
	if err := m.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	m.logger.Info("user created",
		zap.Int64("userID", user.ID),
		zap.String("email", email),
	)
	return user, nil
}

func (m *userManager) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	user, err := m.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found: %d", id)
	}
	return user, nil
}

func (m *userManager) GetUserByCode(ctx context.Context, code string) (*domain.User, error) {
	user, err := m.userRepo.GetByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("get user by code: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found: %s", code)
	}
	return user, nil
}

func (m *userManager) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := m.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user not found: %s", email)
	}
	return user, nil
}

func (m *userManager) UpdateUser(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()
	if err := m.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	m.logger.Info("user updated", zap.Int64("userID", user.ID))
	return nil
}

func (m *userManager) DeleteUser(ctx context.Context, id int64) error {
	if err := m.userRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	m.logger.Info("user deleted", zap.Int64("userID", id))
	return nil
}

func (m *userManager) ListUsers(ctx context.Context, offset, limit int) ([]*domain.User, error) {
	users, err := m.userRepo.List(ctx, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}
