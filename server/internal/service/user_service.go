// Package service for implementing User repository uses
package service

import (
	"fmt"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/fummbly/quickounce/pkg/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo domain.UserRepository
}

func NewUserService(r domain.UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Register(user domain.GenerateUserParams) error {
	if utils.IsEmptyString(user.Username) {
		return domain.ErrInvalidUserCredentials
	}

	if utils.IsEmptyString(user.Email) {
		return domain.ErrInvalidUserCredentials
	}

	if utils.IsEmptyString(user.Password) {
		return domain.ErrInvalidUserCredentials
	}

	hashedpassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), 12)
	if err != nil {
		return err
	}

	newUser := domain.User{
		Username:       user.Username,
		Email:          user.Email,
		HashedPassword: string(hashedpassword),
	}

	err = s.repo.Save(&newUser)
	if err != nil {
		fmt.Printf("Failed to register user: %v\n", err)
	}
	return err
}

func (s *UserService) GetAll() ([]*domain.User, error) {
	return s.repo.FindAll()
}

func (s *UserService) GetOne(id uuid.UUID) (*domain.User, error) {
	if id == uuid.Nil {
		return &domain.User{}, domain.ErrInvalidUserUUID
	}

	return s.repo.Find(id)
}

func (s *UserService) Delete(id uuid.UUID) error {
	if id == uuid.Nil {
		return domain.ErrInvalidUserUUID
	}

	return s.repo.Remove(id)
}
