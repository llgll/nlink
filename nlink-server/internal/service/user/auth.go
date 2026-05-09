package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/domain"
	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// AuthService defines the interface for authentication operations.
// AuthService 定义了认证操作的接口。
type AuthService interface {
	// Register creates a new user account.
	// Register 创建一个新用户账户。
	Register(email, password, nickname string) (*domain.User, error)
	// Login authenticates a user and returns a token.
	// Login 验证用户身份并返回令牌。
	Login(email, password string) (string, error)
	// ValidateToken checks if a token is valid and returns the user ID.
	// ValidateToken 检查令牌是否有效并返回用户ID。
	ValidateToken(token string) (int64, error)
	// Logout invalidates a token.
	// Logout 使令牌失效。
	Logout(token string) error
	// RefreshToken extends the token lifetime.
	// RefreshToken 延长令牌的生命周期。
	RefreshToken(token string) (string, error)
}

// authService is the concrete implementation of AuthService.
// authService 是 AuthService 的具体实现。
type authService struct {
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	cache     *cache.Cache
	config    config.UserConfig
	logger    *zap.Logger
}

// NewAuthService creates a new AuthService.
// NewAuthService 创建一个新的 AuthService。
func NewAuthService(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	c *cache.Cache,
	cfg config.UserConfig,
	logger *zap.Logger,
) AuthService {
	return &authService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		cache:     c,
		config:    cfg,
		logger:    logger.Named("auth"),
	}
}

func (s *authService) Register(email, password, nickname string) (*domain.User, error) {
	ctx := context.Background()

	// Check if email already exists.
	// 检查邮箱是否已存在。
	existing, err := s.userRepo.GetByEmail(ctx, email)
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
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	s.logger.Info("user registered",
		zap.Int64("userID", user.ID),
		zap.String("email", email),
	)
	return user, nil
}

func (s *authService) Login(email, password string) (string, error) {
	ctx := context.Background()

	// Look up user by email.
	// 通过邮箱查找用户。
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("lookup user: %w", err)
	}
	if user == nil {
		return "", fmt.Errorf("invalid credentials")
	}

	// Check user status.
	// 检查用户状态。
	if user.Status != domain.UserStatusActive {
		return "", fmt.Errorf("user account is not active")
	}

	// Verify password against stored hash.
	// 验证密码与存储的哈希值是否匹配。
	if !CheckPassword(password, user.PasswordHash) {
		return "", fmt.Errorf("invalid credentials")
	}

	// Generate token.
	// 生成令牌。
	token, err := generateToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	// Store token in database.
	// 将令牌存储到数据库。
	tokenModel := &domain.UserToken{
		UserID: user.ID,
		Token:  token,
		Status: domain.TokenStatusActive,
	}
	if err := s.tokenRepo.Create(ctx, tokenModel); err != nil {
		return "", fmt.Errorf("store token: %w", err)
	}

	// Cache token -> userID mapping.
	// 缓存 令牌 -> 用户ID 映射。
	s.cache.SetToken(token, user.ID)

	s.logger.Info("user logged in",
		zap.Int64("userID", user.ID),
		zap.String("email", email),
	)
	return token, nil
}

func (s *authService) ValidateToken(token string) (int64, error) {
	// Check cache first.
	// 首先检查缓存。
	if userID, ok := s.cache.GetUserIDByToken(token); ok {
		return userID, nil
	}

	// Cache miss - query database.
	// 缓存未命中 - 查询数据库。
	ctx := context.Background()
	tokenModel, err := s.tokenRepo.GetByToken(ctx, token)
	if err != nil {
		return 0, fmt.Errorf("query token: %w", err)
	}
	if tokenModel == nil {
		return 0, fmt.Errorf("invalid or expired token")
	}

	// Cache the result for next time.
	// 缓存结果以便下次使用。
	s.cache.SetToken(token, tokenModel.UserID)

	return tokenModel.UserID, nil
}

func (s *authService) Logout(token string) error {
	// Remove from cache.
	// 从缓存中移除。
	s.cache.RemoveToken(token)

	// Mark token as expired in database.
	// 在数据库中标记令牌为已过期。
	ctx := context.Background()
	tokenModel, err := s.tokenRepo.GetByToken(ctx, token)
	if err != nil {
		s.logger.Warn("failed to query token for logout", zap.Error(err))
		return nil
	}
	if tokenModel == nil {
		return nil
	}

	tokenModel.Status = domain.TokenStatusExpired
	if err := s.tokenRepo.Update(ctx, tokenModel); err != nil {
		s.logger.Warn("failed to expire token in database", zap.Error(err))
	}

	s.logger.Info("user logged out", zap.Int64("userID", tokenModel.UserID))
	return nil
}

func (s *authService) RefreshToken(token string) (string, error) {
	// Validate old token.
	// 验证旧令牌。
	userID, err := s.ValidateToken(token)
	if err != nil {
		return "", fmt.Errorf("validate token: %w", err)
	}

	// Invalidate old token.
	// 使旧令牌失效。
	s.cache.RemoveToken(token)
	ctx := context.Background()
	oldToken, err := s.tokenRepo.GetByToken(ctx, token)
	if err != nil {
		return "", fmt.Errorf("query old token: %w", err)
	}
	if oldToken != nil {
		oldToken.Status = domain.TokenStatusExpired
		if err := s.tokenRepo.Update(ctx, oldToken); err != nil {
			s.logger.Warn("failed to expire old token", zap.Error(err))
		}
	}

	// Generate new token.
	// 生成新令牌。
	newToken, err := generateToken()
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	// Store new token in database.
	// 将新令牌存储到数据库。
	tokenModel := &domain.UserToken{
		UserID: userID,
		Token:  newToken,
		Status: domain.TokenStatusActive,
	}
	if err := s.tokenRepo.Create(ctx, tokenModel); err != nil {
		return "", fmt.Errorf("store new token: %w", err)
	}

	// Cache new token.
	// 缓存新令牌。
	s.cache.SetToken(newToken, userID)

	s.logger.Info("token refreshed", zap.Int64("userID", userID))
	return newToken, nil
}

// HashPassword hashes a password using bcrypt.
// HashPassword 使用 bcrypt 对密码进行哈希处理。
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword compares a password with a hash.
// CheckPassword 将密码与哈希值进行比较验证。
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// generateToken creates a cryptographically random hex token.
// generateToken 创建一个加密安全的随机十六进制令牌。
func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
