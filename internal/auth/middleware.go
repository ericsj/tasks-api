package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string
const userIDKey contextKey = "authenticated-user-id"

func ContextWithUserId(ctx context.Context, userId int) context.Context {
	return context.WithValue(ctx, userIDKey, userId)
}

func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey).(int)
	return id, ok
}

func (m *TokenManager) RequireAuth(next http.Handler)http.Handler {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		userID, err := m.Parse(parts[1])
		if err != nil {
			http.Error (w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
 	})
}