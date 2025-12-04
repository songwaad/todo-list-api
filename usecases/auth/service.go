package auth

import (
	"errors"
	"todo-api/infra"
	"todo-api/usecases/user"
)

type Service interface {
	Login(username, password string) (string, error)
}

type service struct {
	repo user.Repo
}

func NewService(repo user.Repo) Service {
	return &service{repo: repo}
}

func (s *service) Login(username, password string) (string, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return "", err
	}

	if !infra.CheckPasswordHash(password, user.HashedPassword) {
		return "", errors.New("invalid identity or password")
	}

	t, err := infra.JwtClaims(user)
	if err != nil {
		return "", err
	}

	return t, nil
}
