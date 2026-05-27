package handlers

import (
	"encoding/json"
	"my-first-go-app/internal/models"
	"my-first-go-app/internal/storage"
	"net/http"
	"strconv"
)

type AuthHandler struct {
	Storage *storage.MemoryStorage
}

func NewAuthHandler(storage *storage.MemoryStorage) *AuthHandler {
	return &AuthHandler{Storage: storage}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		sendError(w, "Email и пароль обязательны", http.StatusBadRequest)
		return
	}

	// В реальном проекте здесь нужно хешировать пароль!
	user, err := h.Storage.CreateUser(req.Email, req.Password)
	if err != nil {
		sendError(w, err.Error(), http.StatusConflict)
		return
	}

	// Не возвращаем пароль
	user.Password = ""

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	user, err := h.Storage.FindUserByEmail(req.Email)
	if err != nil {
		sendError(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	// В реальном проекте сравнивайте хеш пароля!
	if user.Password != req.Password {
		sendError(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	// Токен теперь содержит ID пользователя в формате "user-{id}"
	token := "user-" + strconv.Itoa(user.ID)

	response := models.LoginResponse{
		Token: token,
		User:  user,
	}
	response.User.Password = ""

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Вспомогательная функция для отправки ошибок
func sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}
