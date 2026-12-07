package middleware

import (
	"github.com/zeromicro/go-zero-microservice-governance-platform/internal/auth"
	"net/http"
)

func Identity(manager *auth.Manager, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := auth.Bearer(r.Header.Get("Authorization"))
		id, err := manager.Parse(token)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), id)))
	})
}
