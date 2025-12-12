package todo

import (
	"todo-api/entities"

	"gorm.io/gorm"
)

type Repo interface {
	CreateTodo(todo *entities.Todo) (*entities.Todo, error)
	GetTodoByID(todoID uint) (*entities.Todo, error)
	GetTodosByUserID(userID string) ([]entities.Todo, error)

	UpdateTodo(ID uint, updatedTodo *entities.Todo) (*entities.Todo, error)
	DeleteTodo(todoID uint) error
}

type repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) Repo {
	return &repo{db: db}
}

func (r *repo) CreateTodo(todo *entities.Todo) (*entities.Todo, error) {
	if err := r.db.Create(todo).Error; err != nil {
		return nil, err
	}

	todo, err := r.GetTodoByID(todo.ID)
	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (r *repo) GetTodoByID(todoID uint) (*entities.Todo, error) {
	var todo entities.Todo
	if err := r.db.Preload("Category").First(&todo, todoID).Error; err != nil {
		return nil, err
	}
	return &todo, nil
}

func (r *repo) GetTodosByUserID(userID string) ([]entities.Todo, error) {
	var todos []entities.Todo
	if err := r.db.Preload("Category").Where("user_id = ?", userID).Find(&todos).Error; err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *repo) UpdateTodo(ID uint, updatedTodo *entities.Todo) (*entities.Todo, error) {
	todo, err := r.GetTodoByID(ID)
	if err != nil {
		return nil, err
	}

	if updatedTodo.Title != "" {
		todo.Title = updatedTodo.Title
	}

	if updatedTodo.Description != "" {
		todo.Description = updatedTodo.Description
	}

	if updatedTodo.Completed != todo.Completed {
		todo.Completed = updatedTodo.Completed
	}

	if updatedTodo.Priority != 0 {
		todo.Priority = updatedTodo.Priority
	}

	if !updatedTodo.DueDate.IsZero() {
		todo.DueDate = updatedTodo.DueDate
	}

	if updatedTodo.CategoryID != nil {
		todo.CategoryID = updatedTodo.CategoryID
	}

	if err := r.db.Save(todo).Error; err != nil {
		return nil, err
	}

	updatedTodo, err = r.GetTodoByID(ID)
	if err != nil {
		return nil, err
	}

	return updatedTodo, nil
}

func (r *repo) DeleteTodo(todoID uint) error {
	if err := r.db.Delete(&entities.Todo{}, todoID).Error; err != nil {
		return err
	}

	return nil
}
