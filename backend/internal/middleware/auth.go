package middleware

import (
	"net/http"
	"strings"

	"stepabank/internal/handler"
	"stepabank/internal/requestctx"
	"stepabank/internal/service"

	"github.com/sirupsen/logrus"
)

func AuthMiddleware(auth *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				handler.WriteJSON(w, http.StatusUnauthorized, handler.ErrorResponse{Error: "authorization header required"})
				return
			}
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			userID, err := auth.ValidateToken(tokenString)
			if err != nil {
				handler.WriteJSON(w, http.StatusUnauthorized, handler.ErrorResponse{Error: "invalid token"})
				return
			}
			next.ServeHTTP(w, r.WithContext(requestctx.WithUserID(r.Context(), userID)))
		})
	}
}

func LoggingMiddleware(log *logrus.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Infof("%s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	}
}
