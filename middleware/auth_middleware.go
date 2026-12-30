package middleware

import (
	"net/http"
	"restro-backend/utils"
	"strings"
)
func AuthMiddleware(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//getting aithorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == ""{
			http.Error(w, "Authorization token required", http.StatusUnauthorized)
			return
		}

		//extracting token from bearer header
		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimSpace(parts[1])

		//validating jwt
		token, err := utils.ValidateToken(tokenString)

		if err != nil || token == nil || !token.Valid{
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Allow request to continue
		next.ServeHTTP(w, r)
	})
}