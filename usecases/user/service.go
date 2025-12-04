package user

import (
	"todo-api/entities"
	"todo-api/infra"

	"github.com/google/uuid"
)

type Service interface {
	Register(username, password string) (*entities.User, error)

	GetAllUsers() ([]entities.User, error)
	GetUserByUsername(username string) (*entities.User, error)
	GetUserByID(id string) (*entities.User, error)
	DeleteUser(id string) error
}

type service struct {
	repo Repo
}

func NewService(repo Repo) Service {
	return &service{repo: repo}
}

func (s *service) Register(username, password string) (*entities.User, error) {
	id := uuid.New().String()
	hashedPassword, err := infra.HashPassword(password)
	if err != nil {
		return nil, err
	}

	createdUser, err := s.repo.CreateUser(id, username, hashedPassword)
	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (s *service) GetAllUsers() ([]entities.User, error) {
	return s.repo.GetAllUsers()
}

func (s *service) GetUserByUsername(username string) (*entities.User, error) {
	return s.repo.GetUserByUsername(username)
}

func (s *service) GetUserByID(id string) (*entities.User, error) {
	return s.repo.GetUserByID(id)
}

func (s *service) DeleteUser(id string) error {
	return s.repo.DeleteUser(id)
}
