package handlers

import (
	"encoding/json"
	"my-first-go-app/internal/models"
	"my-first-go-app/internal/storage"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type TaskHandler struct {
	Storage *storage.MemoryStorage
}

func NewTaskHandler(storage *storage.MemoryStorage) *TaskHandler {
	return &TaskHandler{Storage: storage}
}

// getUserID извлекает ID пользователя из контекста (устанавливается middleware)
func getUserID(r *http.Request) int {
	// В middleware мы положим userID в контекст
	if userID, ok := r.Context().Value("userID").(int); ok {
		return userID
	}
	return 0
}

func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		sendError(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	tasks, err := h.Storage.GetUserTasks(userID)
	if err != nil {
		sendError(w, "Ошибка получения задач", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		sendError(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	var req models.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		sendError(w, "Заголовок задачи обязателен", http.StatusBadRequest)
		return
	}

	task, err := h.Storage.CreateTask(userID, req.Title, req.Content)
	if err != nil {
		sendError(w, "Ошибка создания задачи", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		sendError(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}

	task, err := h.Storage.GetTaskByID(taskID, userID)
	if err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Задача не найдена", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusForbidden)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		sendError(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}

	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	task, err := h.Storage.UpdateTask(taskID, userID, req.Title, req.Content, req.Completed)
	if err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Задача не найдена", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusForbidden)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID := getUserID(r)
	if userID == 0 {
		sendError(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Неверный ID задачи", http.StatusBadRequest)
		return
	}

	err = h.Storage.DeleteTask(taskID, userID)
	if err != nil {
		if err.Error() == "task not found" {
			sendError(w, "Задача не найдена", http.StatusNotFound)
		} else {
			sendError(w, err.Error(), http.StatusForbidden)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
