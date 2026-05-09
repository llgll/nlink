package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/nlink/nlink-server/internal/repository"
	"go.uber.org/zap"
)

// PasswordService defines the interface for password reset operations.
// PasswordService 定义了密码重置操作的接口。
type PasswordService interface {
	// RequestReset initiates a password reset by generating a reset token.
	// RequestReset 通过生成重置令牌来发起密码重置。
	RequestReset(email string) (resetToken string, err error)
	// VerifyResetToken checks if a reset token is valid.
	// VerifyResetToken 检查重置令牌是否有效。
	VerifyResetToken(token string) (userID int64, err error)
	// ResetPassword changes the password using a valid reset token.
	// ResetPassword 使用有效的重置令牌更改密码。
	ResetPassword(token, newPassword string) error
	// ChangePassword changes the password for an authenticated user.
	// ChangePassword 为已认证的用户更改密码。
	ChangePassword(userID int64, oldPassword, newPassword string) error
}

// passwordService is the concrete implementation of PasswordService.
// passwordService 是 PasswordService 的具体实现。
type passwordService struct {
	userRepo repository.UserRepository
	logger   *zap.Logger
}

// NewPasswordService creates a new PasswordService.
// NewPasswordService 创建一个新的 PasswordService。
func NewPasswordService(userRepo repository.UserRepository, logger *zap.Logger) PasswordService {
	return &passwordService{
		userRepo: userRepo,
		logger:   logger.Named("password"),
	}
}

func (s *passwordService) RequestReset(email string) (string, error) {
	ctx := context.Background()

	// Look up user by email.
	// 通过邮箱查找用户。
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("lookup user: %w", err)
	}
	if user == nil {
		// Don't reveal whether the email exists. Log and return token anyway.
		// 不要暴露邮箱是否存在。记录日志并照常返回令牌。
		s.logger.Warn("password reset requested for non-existent email", zap.String("email", email))
		token, _ := generateResetToken()
		return token, nil
	}

	// Generate reset token.
	// 生成重置令牌。
	token, err := generateResetToken()
	if err != nil {
		return "", fmt.Errorf("generate reset token: %w", err)
	}

	// Note: In a production system, we would store the reset token in a database table
	// with an expiry time and send an email. Since there is no email service or
	// password_resets table, we log the token for now.
	// 注意：在生产系统中，我们会将重置令牌存储到数据库表中并设置过期时间，
	// 同时发送一封邮件。由于目前没有邮件服务或 password_resets 表，
	// 我们暂时将令牌记录到日志中。
	s.logger.Info("password reset requested",
		zap.String("email", email),
		zap.Int64("userID", user.ID),
		zap.String("resetToken", token),
	)
	return token, nil
}

func (s *passwordService) VerifyResetToken(token string) (int64, error) {
	// In a production system, this would look up the token in a password_resets table
	// and verify it hasn't expired. Without that table, we cannot verify tokens.
	// 在生产系统中，这会在 password_resets 表中查找令牌并验证其是否已过期。
	// 由于没有该表，我们无法验证令牌。
	return 0, fmt.Errorf("reset token verification not implemented: no password_resets table")
}

func (s *passwordService) ResetPassword(token, newPassword string) error {
	// Verify token and get user ID.
	// 验证令牌并获取用户ID。
	userID, err := s.VerifyResetToken(token)
	if err != nil {
		return fmt.Errorf("verify reset token: %w", err)
	}

	ctx := context.Background()

	// Get user.
	// 获取用户。
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found: %d", userID)
	}

	// Hash new password.
	// 对新密码进行哈希处理。
	hash, err := HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// Update password in database.
	// 在数据库中更新密码。
	user.PasswordHash = hash
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	s.logger.Info("password reset completed", zap.Int64("userID", userID))
	return nil
}

func (s *passwordService) ChangePassword(userID int64, oldPassword, newPassword string) error {
	ctx := context.Background()

	// Get current user.
	// 获取当前用户。
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return fmt.Errorf("user not found: %d", userID)
	}

	// Verify old password.
	// 验证旧密码。
	if !CheckPassword(oldPassword, user.PasswordHash) {
		return fmt.Errorf("invalid current password")
	}

	// Hash new password.
	// 对新密码进行哈希处理。
	hash, err := HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// Update password in database.
	// 在数据库中更新密码。
	user.PasswordHash = hash
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	s.logger.Info("password changed", zap.Int64("userID", userID))
	return nil
}

// generateResetToken creates a random token for password reset.
// generateResetToken 创建一个用于密码重置的随机令牌。
func generateResetToken() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
