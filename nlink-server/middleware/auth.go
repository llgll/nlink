package middleware

import (
	"context"
	"net/http"

	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
)

// contextKey is a custom type for context keys to avoid collisions.
// contextKey 是自定义的上下文键类型，避免键冲突。
type contextKey string

// UserIDKey is the context key for storing the authenticated user ID.
// UserIDKey 是用于存储已认证用户 ID 的上下文键。
const UserIDKey contextKey = "userID"

// AuthMiddleware returns a middleware that validates Bearer tokens.
// AuthMiddleware 返回一个验证 Bearer 令牌的中间件。
func AuthMiddleware(auth user.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := utils.ExtractToken(r)
			if token == "" {
				utils.WriteJSON(w, http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "missing token",
				})
				return
			}

			userID, err := auth.ValidateToken(token)
			if err != nil {
				utils.WriteJSON(w, http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "invalid token",
				})
				return
			}

			// Store user ID in request context.
			// 将用户 ID 存储到请求上下文中。
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID extracts the user ID from the context.
// GetUserID 从上下文中提取用户 ID。
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}
