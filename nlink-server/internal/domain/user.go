package domain

import "time"

// UserStatus represents the status of a user account.
// UserStatus 表示用户账户的状态。
type UserStatus int

const (
	// UserStatusInactive indicates the user account is inactive (not yet activated).
	// UserStatusInactive 表示用户账户未激活（尚未激活）。
	UserStatusInactive UserStatus = 0
	// UserStatusActive indicates the user account is active and can log in.
	// UserStatusActive 表示用户账户已激活，可以登录。
	UserStatusActive UserStatus = 1
	// UserStatusDisabled indicates the user account has been disabled by an admin.
	// UserStatusDisabled 表示用户账户已被管理员禁用。
	UserStatusDisabled UserStatus = 2
)

// User represents a registered user in the nl_user table.
// User 表示 nl_user 表中的一位注册用户。
type User struct {
	// ID is the primary key of the user.
	// ID 是用户的主键。
	ID int64 `json:"id" db:"id"`
	// UserCode is the globally unique business code for the user (format: USR_ULID).
	// UserCode 是用户的全局唯一业务Code（格式: USR_ULID）。
	UserCode string `json:"user_code" db:"user_code"`
	// Email is the user's email address, used for login.
	// Email 是用户的邮箱地址，用于登录。
	Email string `json:"email" db:"email"`
	// PasswordHash is the bcrypt hash of the user's password (hidden from JSON).
	// PasswordHash 是用户密码的 bcrypt 哈希值（JSON 中隐藏）。
	PasswordHash string `json:"-" db:"password_hash"`
	// Nickname is the display name of the user.
	// Nickname 是用户的显示名称。
	Nickname string `json:"nickname" db:"nickname"`
	// Status indicates whether the account is active, inactive, or disabled.
	// Status 表示账户是否激活、未激活或已禁用。
	Status UserStatus `json:"status" db:"status"`
	// CreatedAt is the timestamp when the user was created.
	// CreatedAt 是用户创建时的时间戳。
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	// UpdatedAt is the timestamp when the user was last updated.
	// UpdatedAt 是用户最后更新的时间戳。
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
