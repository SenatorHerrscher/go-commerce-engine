package middleware

import (
	"context"
	"net/http"
	"shopping-api/internal/auth"
	"strings"
)

type contextkey string

const UserIdKey contextkey = "user_id"
const UserRoleKey contextkey = "role"

func AuthMiddleware(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHandler := r.Header.Get("Authorization")
		if authHandler == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}
		parts := strings.Split(authHandler, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid Authorization header", http.StatusUnauthorized)
			return
		}
		claims, err := auth.ParseToken(parts[1])
		if err != nil {
			http.Error(w, "Invalid or Expired Token", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), UserIdKey, claims.UserId)
		ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func GetUserID(r *http.Request) (int, bool) {
	id, ok := r.Context().Value(UserIdKey).(int)
	return id, ok
}

func GetRole(r *http.Request) (string, bool) {
	role, ok := r.Context().Value(UserRoleKey).(string)
	return role, ok
}
