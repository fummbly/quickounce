package json

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserJSONParams for creating a user
type CreateUserJSONParams struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// UserJSON struct for respresentation of User
type UserJSON struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
}
