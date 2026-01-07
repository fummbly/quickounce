package domain

import "github.com/google/uuid"

type UserRepository interface {
	Save(*User) error
	Find(uuid.UUID) (*User, error)
	FindAll() ([]*User, error)
	Remove(uuid.UUID) error
}
