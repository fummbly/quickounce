// Package ports includes interfaces for services of the backend
package ports

import (
	"context"

	"github.com/fummbly/quickounce/internal/domain"
)

// UserService interface for interactions
type UserService interface {
	// add user to database function
	AddUser(username, email, hashedPassword string, ctx context.Context) (*domain.User, error)
	// get specified user function
	GetUser(username string, ctx context.Context) (*domain.User, error)
	// get all users function
	GetUsers(ctx context.Context) ([]*domain.User, error)
}

// UserRepository interface for databases
type UserRepository interface {
	// fuction for adding user to repository
	CreateUser(ctx context.Context, arg domain.CreateUserParams) (domain.User, error)
	// fucntion for getting user by email from repository
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	// fucntion for getting user by username from repository
	GetUserByUsername(ctx context.Context, username string) (domain.User, error)
	// fucntion for getting all users
	GetUsers(ctx context.Context) ([]domain.User, error)
}
