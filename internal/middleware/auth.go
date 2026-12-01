package middleware

import (
	"context"
	"net/http"
	"strings"

	"demo-go-rebuild/internal/services"
	"demo-go-rebuild/pkg/response"
)

type ctxKey string

const userKey ctxKey = "auth-user"

func RequireToken(auth *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				response.Unauthorized(w, "缺少Authorization头")
				return
			}

			const prefix = "Bearer "
			if !strings.HasPrefix(header, prefix) {
				response.Unauthorized(w, "Authorization头格式错误")
				return
			}

			user, ok := auth.Lookup(strings.TrimSpace(header[len(prefix):]))
			if !ok {
				response.Unauthorized(w, "无效的token")
				return
			}

			ctx := context.WithValue(r.Context(), userKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func currentUser(r *http.Request) services.AuthUser {
	user, _ := r.Context().Value(userKey).(services.AuthUser)
	return user
}

func Username(r *http.Request) string {
	return currentUser(r).Username
}

func UserID(r *http.Request) uint {
	return currentUser(r).ID
}
