// Package domain for defining database types
package domain

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserParams
type CreateUserParams struct {
	Email            string
	Username         string
	HashshedPassword string
}

// User struct
type User struct {
	ID             uuid.UUID `json:"id"`
	Username       string    `json:"username"`
	Email          string    `json:"email"`
	HashedPassword string
	CreatedAt      time.Time `json:"created-at"`
	UpdatedAt      time.Time `json:"updated-at"`
}
