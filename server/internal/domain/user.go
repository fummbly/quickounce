// Package domain for defining database types
package domain

import (
	"errors"
	"time"

	"github.com/fummbly/quickounce/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrFailedToCreateUser     = errors.New("failed to create user")
	ErrInvalidUserCredentials = errors.New("invalid user credentials")
	ErrInvaliduserData        = errors.New("cannot save invalid user data")
	ErrInvalidUserUUID        = errors.New("invalid user uuid")
	ErrDataNotUnique          = errors.New("data is not unique")
)

type GenerateUserParams struct {
	Username string
	Email    string
	Password string
}

// User struct
type User struct {
	ID             uuid.UUID `json:"id"`
	Username       string    `gorm:"unique" json:"username"`
	Email          string    `gorm:"unique" json:"email"`
	HashedPassword string    `json:"-"`
	CreatedAt      time.Time `json:"created-at"`
	UpdatedAt      time.Time `json:"updated-at"`
}

func (user *User) IsValid() bool {
	if user.ID == uuid.Nil {
		return false
	}

	if utils.IsEmptyString(user.Username) {
		return false
	}

	if utils.IsEmptyString(user.Email) {
		return false
	}

	if utils.IsEmptyString(user.HashedPassword) {
		return false
	}

	return true
}

func (user *User) BeforeCreate(tx *gorm.DB) (err error) {
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = time.Now()
	}

	if !user.IsValid() {
		return ErrInvaliduserData
	}

	return
}
