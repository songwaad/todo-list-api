package category

import "todo-api/entities"

type Service interface {
	CreateCategory(category *entities.Category) (*entities.Category, error)
	GetCategoryByID(categoryID uint) (*entities.Category, error)
	GetCategoriesByUserID(userID string) ([]entities.Category, error)
	UpdateCategory(ID uint, UpdatedCategory *entities.Category) (*entities.Category, error)
	DeleteCategory(categoryID uint) error
}

type service struct {
	repo Repo
}

func NewService(repo Repo) Service {
	return &service{repo: repo}
}

func (s *service) CreateCategory(category *entities.Category) (*entities.Category, error) {
	return s.repo.CreateCategory(category)
}

func (s *service) GetCategoryByID(categoryID uint) (*entities.Category, error) {
	return s.repo.GetCategoryByID(categoryID)
}

func (s *service) GetCategoriesByUserID(userID string) ([]entities.Category, error) {
	return s.repo.GetCategoriesByUserID(userID)
}

func (s *service) UpdateCategory(ID uint, UpdatedCategory *entities.Category) (*entities.Category, error) {
	return s.repo.UpdateCategory(ID, UpdatedCategory)
}

func (s *service) DeleteCategory(categoryID uint) error {
	return s.repo.DeleteCategory(categoryID)
}
