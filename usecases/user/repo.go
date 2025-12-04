package user

import (
	"todo-api/entities"

	"gorm.io/gorm"
)

type Repo interface {
	CreateUser(id, username, hashedPassword string) (*entities.User, error)

	GetAllUsers() ([]entities.User, error)
	GetUserByUsername(username string) (*entities.User, error)
	GetUserByID(id string) (*entities.User, error)

	DeleteUser(id string) error
}

type repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) Repo {
	return &repo{db: db}
}

func (r *repo) CreateUser(id, username, hashedPassword string) (*entities.User, error) {
	user := &entities.User{
		ID:             id,
		Username:       username,
		HashedPassword: hashedPassword,
	}
	if err := r.db.Create(user).Error; err != nil {
		return nil, err
	}

	user, _ = r.GetUserByID(user.ID)

	return user, nil
}

func (r *repo) GetAllUsers() ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

func (r *repo) GetUserByUsername(username string) (*entities.User, error) {
	var user entities.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repo) GetUserByID(id string) (*entities.User, error) {
	var user entities.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repo) DeleteUser(id string) error {
	return r.db.Delete(&entities.User{}, "id = ?", id).Error
}
