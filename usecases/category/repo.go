package category

import (
	"todo-api/entities"

	"gorm.io/gorm"
)

type Repo interface {
	CreateCategory(category *entities.Category) (*entities.Category, error)
	GetCategoryByID(categoryID uint) (*entities.Category, error)
	GetCategoriesByUserID(userID string) ([]entities.Category, error)

	UpdateCategory(ID uint, UpdatedCategory *entities.Category) (*entities.Category, error)
	DeleteCategory(categoryID uint) error
}

type repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) Repo {
	return &repo{db: db}
}

func (r *repo) CreateCategory(category *entities.Category) (*entities.Category, error) {
	if err := r.db.Create(category).Error; err != nil {
		return nil, err
	}

	category, err := r.GetCategoryByID(category.ID)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (r *repo) GetCategoryByID(categoryID uint) (*entities.Category, error) {
	var category entities.Category
	if err := r.db.First(&category, categoryID).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *repo) GetCategoriesByUserID(userID string) ([]entities.Category, error) {
	var categories []entities.Category
	if err := r.db.Where("user_id = ?", userID).Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *repo) UpdateCategory(ID uint, UpdatedCategory *entities.Category) (*entities.Category, error) {
	category, err := r.GetCategoryByID(ID)
	if err != nil {
		return nil, err
	}

	if UpdatedCategory.Name != "" {
		category.Name = UpdatedCategory.Name
	}

	if err := r.db.Save(category).Error; err != nil {
		return nil, err
	}

	category, err = r.GetCategoryByID(ID)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (r *repo) DeleteCategory(categoryID uint) error {
	if err := r.db.Delete(&entities.Category{}, categoryID).Error; err != nil {
		return err
	}
	return nil
}
