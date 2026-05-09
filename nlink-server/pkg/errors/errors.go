package errors

import (
	"fmt"
)

// Error codes for different error categories.
const (
	// Auth errors (1001-1005)
	CodeAuthFailed        = 1001
	CodeTokenExpired      = 1002
	CodeTokenInvalid      = 1003
	CodePermissionDenied  = 1004
	CodeUserNotFound      = 1005

	// P2P errors (2001-2002)
	CodeP2PHolePunchFailed = 2001
	CodeP2PConnectionFailed = 2002

	// Database errors (3001)
	CodeDatabaseError = 3001

	// Port forward errors (4001-4009)
	CodePortForwardRuleNotFound    = 4001
	CodePortForwardRuleLimit       = 4002
	CodePortForwardConnLimit       = 4003
	CodePortForwardDisabled        = 4004
	CodePortForwardInvalidTarget   = 4005
	CodePortForwardAlreadyExists   = 4006
	CodePortForwardTunnelFailed    = 4007
	CodePortForwardQuicFailed      = 4008
	CodePortForwardBatchPunchFailed = 4009
)

// Error messages for each error code.
var errorMessages = map[int]string{
	CodeAuthFailed:                 "authentication failed",
	CodeTokenExpired:               "token has expired",
	CodeTokenInvalid:               "invalid token",
	CodePermissionDenied:           "permission denied",
	CodeUserNotFound:               "user not found",
	CodeP2PHolePunchFailed:         "P2P hole punch failed",
	CodeP2PConnectionFailed:        "P2P connection failed",
	CodeDatabaseError:              "database error",
	CodePortForwardRuleNotFound:    "port forward rule not found",
	CodePortForwardRuleLimit:       "port forward rule limit reached",
	CodePortForwardConnLimit:       "port forward connection limit reached",
	CodePortForwardDisabled:        "port forwarding is disabled",
	CodePortForwardInvalidTarget:   "invalid port forward target",
	CodePortForwardAlreadyExists:   "port forward rule already exists",
	CodePortForwardTunnelFailed:    "port forward tunnel failed",
	CodePortForwardQuicFailed:      "port forward QUIC connection failed",
	CodePortForwardBatchPunchFailed: "port forward batch hole punch failed",
}

// AppError represents an application-level error with an error code.
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
	Err     error  `json:"-"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("[%d] %s: %s", e.Code, e.Message, e.Detail)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error.
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithDetail adds detail information to the error.
func (e *AppError) WithDetail(detail string) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Detail:  detail,
		Err:     e.Err,
	}
}

// WithError wraps an underlying error.
func (e *AppError) WithError(err error) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Detail:  e.Detail,
		Err:     err,
	}
}

// New creates a new AppError with the given code and message.
func New(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// Newf creates a new AppError with a formatted message.
func Newf(code int, format string, args ...interface{}) *AppError {
	return &AppError{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

// FromCode creates an AppError from a predefined error code.
func FromCode(code int) *AppError {
	msg, ok := errorMessages[code]
	if !ok {
		msg = fmt.Sprintf("unknown error code: %d", code)
	}
	return &AppError{
		Code:    code,
		Message: msg,
	}
}

// FromCodeWithDetail creates an AppError from a predefined error code with detail.
func FromCodeWithDetail(code int, detail string) *AppError {
	err := FromCode(code)
	err.Detail = detail
	return err
}

// FromCodeWithError wraps an existing error with a predefined error code.
func FromCodeWithError(code int, err error) *AppError {
	appErr := FromCode(code)
	appErr.Err = err
	if err != nil {
		appErr.Detail = err.Error()
	}
	return appErr
}

// Convenience constructors for common errors.

// AuthFailed creates an authentication failed error.
func AuthFailed(detail string) *AppError {
	return FromCodeWithDetail(CodeAuthFailed, detail)
}

// TokenExpired creates a token expired error.
func TokenExpired() *AppError {
	return FromCode(CodeTokenExpired)
}

// TokenInvalid creates an invalid token error.
func TokenInvalid(detail string) *AppError {
	return FromCodeWithDetail(CodeTokenInvalid, detail)
}

// PermissionDenied creates a permission denied error.
func PermissionDenied(detail string) *AppError {
	return FromCodeWithDetail(CodePermissionDenied, detail)
}

// UserNotFound creates a user not found error.
func UserNotFound(detail string) *AppError {
	return FromCodeWithDetail(CodeUserNotFound, detail)
}

// P2PHolePunchFailed creates a P2P hole punch failed error.
func P2PHolePunchFailed(err error) *AppError {
	return FromCodeWithError(CodeP2PHolePunchFailed, err)
}

// P2PConnectionFailed creates a P2P connection failed error.
func P2PConnectionFailed(err error) *AppError {
	return FromCodeWithError(CodeP2PConnectionFailed, err)
}

// DatabaseError creates a database error.
func DatabaseError(err error) *AppError {
	return FromCodeWithError(CodeDatabaseError, err)
}

// PortForwardRuleNotFound creates a port forward rule not found error.
func PortForwardRuleNotFound(detail string) *AppError {
	return FromCodeWithDetail(CodePortForwardRuleNotFound, detail)
}

// PortForwardRuleLimit creates a port forward rule limit error.
func PortForwardRuleLimit(detail string) *AppError {
	return FromCodeWithDetail(CodePortForwardRuleLimit, detail)
}

// PortForwardConnLimit creates a port forward connection limit error.
func PortForwardConnLimit(detail string) *AppError {
	return FromCodeWithDetail(CodePortForwardConnLimit, detail)
}

// PortForwardDisabled creates a port forward disabled error.
func PortForwardDisabled() *AppError {
	return FromCode(CodePortForwardDisabled)
}

// IsAppError checks if an error is an AppError and returns it.
func IsAppError(err error) (*AppError, bool) {
	if err == nil {
		return nil, false
	}
	if appErr, ok := err.(*AppError); ok {
		return appErr, true
	}
	return nil, false
}

// GetCode extracts the error code from an error. Returns 0 if not an AppError.
func GetCode(err error) int {
	if appErr, ok := IsAppError(err); ok {
		return appErr.Code
	}
	return 0
}
