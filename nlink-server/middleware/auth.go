package middleware

import (
	"context"
	"net/http"

	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/pkg/utils"
)

// contextKey 是自定义的上下文键类型，避免键冲突。
type contextKey string

// UserIDKey 是用于存储已认证用户 ID 的上下文键。
const UserIDKey contextKey = "userID"

// AuthMiddleware 返回一个验证 Bearer token 的中间件。
func AuthMiddleware(auth user.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := utils.ExtractToken(r)
			if token == "" {
				utils.RespFail(w, http.StatusUnauthorized, "missing token")
				return
			}

			userID, err := auth.ValidateToken(token)
			if err != nil {
				utils.RespFail(w, http.StatusUnauthorized, "invalid token")
				return
			}

			// 将用户 ID 存储到请求上下文中。
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID 从上下文中提取用户 ID。
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}
