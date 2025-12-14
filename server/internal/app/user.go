// Package app for creating business logic for datatypes
package app

import (
	"context"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/fummbly/quickounce/internal/ports"
)

// UserLogic struct
type UserLogic struct {
	Repo ports.UserRepository
}

// AddUser to database function
func (u *UserLogic) AddUser(username, email, hashedPassword string, ctx context.Context) (*domain.User, error) {
	// Create user within repository
	user, err := u.Repo.CreateUser(ctx, domain.CreateUserParams{
		Email:            email,
		Username:         username,
		HashshedPassword: hashedPassword,
	})
	// if err return with error
	if err != nil {
		return nil, err
	}

	// return user
	return &user, nil
}

// GetUser by username function
func (u *UserLogic) GetUser(username string, ctx context.Context) (*domain.User, error) {
	// Get user from database
	user, err := u.Repo.GetUserByUsername(ctx, username)
	// if err return with error
	if err != nil {
		return nil, err
	}

	// return user
	return &user, nil
}

// GetUsers to get all users in database
func (u *UserLogic) GetUsers(ctx context.Context) (*[]domain.User, error) {
	// get users
	users, err := u.Repo.GetUsers(ctx)
	// if err return with error
	if err != nil {
		return nil, err
	}

	// return Users array
	return &users, nil
}
