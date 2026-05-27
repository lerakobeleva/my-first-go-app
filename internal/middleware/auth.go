package middleware

import (
	"context"
	"my-first-go-app/internal/storage"
	"net/http"
	"strconv"
	"strings"
)

func AuthMiddleware(storage *storage.MemoryStorage) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Получаем заголовок Authorization
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				sendAuthError(w)
				return
			}

			// Ожидаем формат "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				sendAuthError(w)
				return
			}

			token := parts[1]

			// Парсим токен: ожидаем формат "user-{id}"
			// Например: "user-1", "user-2"
			if !strings.HasPrefix(token, "user-") {
				sendAuthError(w)
				return
			}

			// Извлекаем ID из токена
			idStr := strings.TrimPrefix(token, "user-")
			userID, err := strconv.Atoi(idStr)
			if err != nil {
				sendAuthError(w)
				return
			}

			// Проверяем, существует ли пользователь с таким ID
			_, err = storage.FindUserByID(userID)
			if err != nil {
				sendAuthError(w)
				return
			}

			// Кладём userID в контекст запроса
			ctx := context.WithValue(r.Context(), "userID", userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func sendAuthError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"error": "Необходима авторизация"}`))
}

// LoggingMiddleware для логирования запросов
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		println("📥 Запрос:", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
