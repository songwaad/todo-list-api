package todo

import "todo-api/entities"

type Service interface {
	CreateTodo(todo *entities.Todo) (*entities.Todo, error)
	GetTodoByID(todoID uint) (*entities.Todo, error)
	GetTodosByUserID(userID string) ([]entities.Todo, error)
	UpdateTodo(ID uint, updatedTodo *entities.Todo) (*entities.Todo, error)
	DeleteTodo(todoID uint) error
}

type service struct {
	repo Repo
}

func NewService(repo Repo) Service {
	return &service{repo: repo}
}

func (s *service) CreateTodo(todo *entities.Todo) (*entities.Todo, error) {
	return s.repo.CreateTodo(todo)
}

func (s *service) GetTodoByID(todoID uint) (*entities.Todo, error) {
	return s.repo.GetTodoByID(todoID)
}

func (s *service) GetTodosByUserID(userID string) ([]entities.Todo, error) {
	return s.repo.GetTodosByUserID(userID)
}

func (s *service) UpdateTodo(ID uint, updatedTodo *entities.Todo) (*entities.Todo, error) {
	return s.repo.UpdateTodo(ID, updatedTodo)
}

func (s *service) DeleteTodo(todoID uint) error {
	return s.repo.DeleteTodo(todoID)
}
