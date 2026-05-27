package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"my-first-go-app/internal/handlers"
	myMiddleware "my-first-go-app/internal/middleware"
	"my-first-go-app/internal/storage"
)

func main() {
	// Создаём хранилище и обработчики
	store := storage.NewMemoryStorage()
	authHandler := handlers.NewAuthHandler(store)
	taskHandler := handlers.NewTaskHandler(store)

	// Создаём роутер
	r := chi.NewRouter()

	r.Use(middleware.Logger)              // Логирование запросов
	r.Use(middleware.Recoverer)           // Восстановление после паники
	r.Use(myMiddleware.LoggingMiddleware) // Наш кастомный логгер

	// Главная страница (веб-интерфейс)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/index.html")
	})

	// Публичные маршруты (не требуют авторизации)
	r.Get("/health", handlers.HealthCheck)
	r.Post("/api/register", authHandler.Register)
	r.Post("/api/login", authHandler.Login)

	// Защищённые маршруты (требуют авторизацию)
	r.Group(func(r chi.Router) {
		r.Use(myMiddleware.AuthMiddleware(store))

		r.Get("/api/tasks", taskHandler.GetAllTasks)
		r.Post("/api/tasks", taskHandler.CreateTask)
		r.Get("/api/tasks/{id}", taskHandler.GetTaskByID)
		r.Put("/api/tasks/{id}", taskHandler.UpdateTask)
		r.Delete("/api/tasks/{id}", taskHandler.DeleteTask)
	})

	// Запуск сервера
	port := ":8080"
	fmt.Printf("🚀 Сервер запущен на http://localhost%s\n", port)
	fmt.Println("\n✨ Теперь открой браузер: http://localhost:8080/")

	if err := http.ListenAndServe(port, r); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
	}
}
