package service

import (
	"testing"
	"time"

	"github.com/fummbly/quickounce/internal/adapters/mocks"
	"github.com/fummbly/quickounce/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUserRegister(t *testing.T) {
	type RegisterUserTest struct {
		TestName      string
		User          domain.GenerateUserParams
		ExpectedError error
	}

	tests := []RegisterUserTest{
		{
			TestName: "Create user: Success",
			User: domain.GenerateUserParams{
				Username: "testuser",
				Email:    "test@test.com",
				Password: "testpassword",
			},
			ExpectedError: nil,
		},
		{
			TestName: "Create user: No Username",
			User: domain.GenerateUserParams{
				Username: "",
				Email:    "test@test.com",
				Password: "testpassword",
			},
			ExpectedError: domain.ErrInvalidUserCredentials,
		},
		{
			TestName: "Create user:No Email",
			User: domain.GenerateUserParams{
				Username: "testuser",
				Email:    "",
				Password: "testpassword",
			},
			ExpectedError: domain.ErrInvalidUserCredentials,
		},
		{
			TestName: "Create user:No password",
			User: domain.GenerateUserParams{
				Username: "testuser",
				Email:    "test@test.com",
				Password: "",
			},
			ExpectedError: domain.ErrInvalidUserCredentials,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := NewUserService(&mocks.MockUserRepository{})
			err := svc.Register(test.User)
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
			}
		})
	}
}

func TestUserGetAll(t *testing.T) {
	type GetAllUsersTest struct {
		TestName      string
		Expected      []*domain.User
		ExpectedError error
	}

	tests := []GetAllUsersTest{
		{
			TestName: "Get all users",
			Expected: []*domain.User{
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
			},
			ExpectedError: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := NewUserService(&mocks.MockUserRepository{})
			users, err := svc.GetAll()
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
				assert.Equal(t, test.Expected, users)
			}
		})
	}
}

func TestUserGetOne(t *testing.T) {
	type GetOneUserTest struct {
		TestName      string
		ID            uuid.UUID
		Expected      *domain.User
		ExpectedError error
	}

	tests := []GetOneUserTest{
		{
			TestName: "Get one user: Success",
			ID:       uuid.MustParse("7d699fc0-3b70-4b8f-bcb1-4a83b98124af"),
			Expected: &domain.User{
				ID:             uuid.MustParse("7d699fc0-3b70-4b8f-bcb1-4a83b98124af"),
				Username:       "testuser",
				Email:          "test@test.com",
				HashedPassword: "testpassword",
				CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
				UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
			},
			ExpectedError: nil,
		},
		{
			TestName:      "Get one user: No UUID",
			ID:            uuid.Nil,
			Expected:      &domain.User{},
			ExpectedError: domain.ErrInvalidUserUUID,
		},
	}
	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := NewUserService(&mocks.MockUserRepository{})
			user, err := svc.GetOne(test.ID)
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
				assert.Equal(t, test.Expected, user)
			}
		})
	}
}

func TestUserDelete(t *testing.T) {
	type DeleteUserTest struct {
		TestName      string
		ID            uuid.UUID
		ExpectedError error
	}

	tests := []DeleteUserTest{
		{
			TestName:      "Delete user: Success",
			ID:            uuid.MustParse("7d699fc0-3b70-4b8f-bcb1-4a83b98124af"),
			ExpectedError: nil,
		},
		{
			TestName:      "Delete user: No ID",
			ID:            uuid.Nil,
			ExpectedError: domain.ErrInvalidUserUUID,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := NewUserService(&mocks.MockUserRepository{})
			err := svc.Delete(test.ID)
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
			}
		})
	}
}
