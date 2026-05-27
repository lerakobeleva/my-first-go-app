package storage

import (
	"errors"
	"my-first-go-app/internal/models"
	"sync"
	"time"
)

// MemoryStorage — хранилище в оперативной памяти
type MemoryStorage struct {
	users     map[int]models.User
	tasks     map[int]models.Task
	userTasks map[int][]int // userID -> []taskID
	userIDSeq int
	taskIDSeq int
	mu        sync.RWMutex // для безопасности при параллельных запросах
}

// NewMemoryStorage — создаёт новое хранилище
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:     make(map[int]models.User),
		tasks:     make(map[int]models.Task),
		userTasks: make(map[int][]int),
		userIDSeq: 1,
		taskIDSeq: 1,
	}
}

// User methods

func (s *MemoryStorage) CreateUser(email, password string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Проверяем, не существует ли уже пользователь с таким email
	for _, u := range s.users {
		if u.Email == email {
			return models.User{}, errors.New("user already exists")
		}
	}

	user := models.User{
		ID:       s.userIDSeq,
		Email:    email,
		Password: password, // пока так, позже добавим хеширование
	}
	s.users[user.ID] = user
	s.userIDSeq++
	return user, nil
}

func (s *MemoryStorage) FindUserByEmail(email string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, errors.New("user not found")
}

func (s *MemoryStorage) FindUserByID(id int) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return models.User{}, errors.New("user not found")
	}
	return user, nil
}

// Task methods

func (s *MemoryStorage) CreateTask(userID int, title, content string) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	task := models.Task{
		ID:        s.taskIDSeq,
		Title:     title,
		Content:   content,
		UserID:    userID,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.tasks[task.ID] = task
	s.userTasks[userID] = append(s.userTasks[userID], task.ID)
	s.taskIDSeq++
	return task, nil
}

func (s *MemoryStorage) GetUserTasks(userID int) ([]models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	taskIDs, ok := s.userTasks[userID]
	if !ok {
		return []models.Task{}, nil
	}

	tasks := make([]models.Task, 0, len(taskIDs))
	for _, id := range taskIDs {
		if task, ok := s.tasks[id]; ok {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (s *MemoryStorage) GetTaskByID(taskID, userID int) (models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return models.Task{}, errors.New("task not found")
	}
	if task.UserID != userID {
		return models.Task{}, errors.New("access denied")
	}
	return task, nil
}

func (s *MemoryStorage) UpdateTask(taskID, userID int, title, content string, completed bool) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return models.Task{}, errors.New("task not found")
	}
	if task.UserID != userID {
		return models.Task{}, errors.New("access denied")
	}

	if title != "" {
		task.Title = title
	}
	if content != "" {
		task.Content = content
	}
	task.Completed = completed
	task.UpdatedAt = time.Now()
	s.tasks[taskID] = task
	return task, nil
}

func (s *MemoryStorage) DeleteTask(taskID, userID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[taskID]
	if !ok {
		return errors.New("task not found")
	}
	if task.UserID != userID {
		return errors.New("access denied")
	}

	delete(s.tasks, taskID)

	// Удаляем из списка userTasks
	taskIDs := s.userTasks[userID]
	for i, id := range taskIDs {
		if id == taskID {
			s.userTasks[userID] = append(taskIDs[:i], taskIDs[i+1:]...)
			break
		}
	}
	return nil
}
