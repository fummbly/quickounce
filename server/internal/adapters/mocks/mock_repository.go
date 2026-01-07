// Package mocks is for creating mock setups for testing components
package mocks

import (
	"time"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/google/uuid"
)

type MockUserRepository struct{}

func (m *MockUserRepository) Save(user *domain.User) error {
	user.ID = uuid.New()
	if !user.IsValid() {
		return domain.ErrInvaliduserData
	}

	return nil
}

func (m *MockUserRepository) Find(id uuid.UUID) (*domain.User, error) {
	if id == uuid.Nil {
		return &domain.User{}, domain.ErrInvalidUserCredentials
	}

	return &domain.User{
		ID:             id,
		Username:       "testuser",
		Email:          "test@test.com",
		HashedPassword: "testpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	}, nil
}

func (m *MockUserRepository) FindAll() ([]*domain.User, error) {
	return []*domain.User{
		{
			ID:             uuid.MustParse("66162791-9048-4c31-b13e-867beda7c342"),
			Username:       "testuser",
			Email:          "test@test.com",
			HashedPassword: "testpassword",
			CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
			UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		},
		{
			ID:             uuid.MustParse("7d699fc0-3b70-4b8f-bcb1-4a83b98124af"),
			Username:       "otheruser",
			Email:          "jeff@test.com",
			HashedPassword: "hsdjfsdf",
			CreatedAt:      time.Date(2025, 0o2, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
			UpdatedAt:      time.Date(2025, 0o2, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		},
	}, nil
}

func (m *MockUserRepository) Remove(id uuid.UUID) error {
	if id == uuid.Nil {
		return domain.ErrInvalidUserCredentials
	}

	return nil
}
