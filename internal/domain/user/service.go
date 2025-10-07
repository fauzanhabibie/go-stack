package user

import (
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(name, email, password string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Register(name, email, password string) error {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := &User{
		Name:     name,
		Email:    email,
		Password: string(hashed),
	}

	return s.repo.Create(user)
}
