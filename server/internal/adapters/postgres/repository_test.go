package postgres

import (
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/fummbly/quickounce/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	userTestPGRepo domain.UserRepository
	testDB         *gorm.DB
)

func TestMain(m *testing.M) {
	conn := PostgresDBCreds{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "postgres",
		DBName:   "testdb",
	}
	connString := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		conn.Host,
		conn.Port,
		conn.User,
		conn.DBName,
		conn.Password,
	)

	var err error

	testDB, err = gorm.Open(postgres.Open(connString), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("Failed to open db: %v", err)
	}

	userTestDB, err := gorm.Open(postgres.Open(connString), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("Failed to open db: %v", err)
	}

	userTestPGRepo = NewPostgresRepository(userTestDB)

	code := m.Run()

	os.Exit(code)
}

func Teardown() {
	testDB.Exec("DELETE FROM users")
}

func TestCreateUser(t *testing.T) {
	type CreateUserTest struct {
		TestName      string
		User          domain.GenerateUserParams
		ExpectedError error
	}

	tests := []CreateUserTest{
		{
			TestName: "Create user: Success",
			User: domain.GenerateUserParams{
				Username: "testusername",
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
			TestName: "Create user: No Email",
			User: domain.GenerateUserParams{
				Username: "testusername",
				Email:    "",
				Password: "testpassword",
			},
			ExpectedError: domain.ErrInvalidUserCredentials,
		},
		{
			TestName: "Create user: No Password",
			User: domain.GenerateUserParams{
				Username: "testusername",
				Email:    "test@test.com",
				Password: "",
			},
			ExpectedError: domain.ErrInvalidUserCredentials,
		},
		{
			TestName: "Create user: Duplicate Username",
			User: domain.GenerateUserParams{
				Username: "testusername",
				Email:    "test@jeff.com",
				Password: "testpassword",
			},
			ExpectedError: domain.ErrDataNotUnique,
		},
		{
			TestName: "Create user: Duplicate Email",
			User: domain.GenerateUserParams{
				Username: "jacobman",
				Email:    "test@test.com",
				Password: "testpassword",
			},
			ExpectedError: domain.ErrDataNotUnique,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := service.NewUserService(userTestPGRepo)
			err := svc.Register(test.User)
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
				user := domain.User{}
				result := testDB.First(&user)

				if result.Error != nil {
					t.Fatalf("Failed to get user: %v\n", result.Error)
				}
				assert.Equal(t, test.User.Username, user.Username)
				assert.Equal(t, test.User.Email, user.Email)
			}
		})
	}

	t.Cleanup(Teardown)
}

func TestGetUser(t *testing.T) {
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
		Username:       "testusername",
		Email:          "test@test.com",
		HashedPassword: "testpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
		Username:       "jeffguy",
		Email:          "jeff@test.com",
		HashedPassword: "jeffpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
		Username:       "anniegirl",
		Email:          "annie@gmail.com",
		HashedPassword: "anniepassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})

	type GetUserTest struct {
		TestName       string
		ID             uuid.UUID
		ExpectedResult *domain.User
		ExpectedError  error
	}

	tests := []GetUserTest{
		{
			TestName: "Get User: testusername",
			ID:       uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
			ExpectedResult: &domain.User{
				ID:             uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
				Username:       "testusername",
				Email:          "test@test.com",
				HashedPassword: "testpassword",
				CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
			},
			ExpectedError: nil,
		},
		{
			TestName: "Get User: jeffguy",
			ID:       uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
			ExpectedResult: &domain.User{
				ID:             uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
				Username:       "jeffguy",
				Email:          "jeff@test.com",
				HashedPassword: "jeffpassword",
				CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
			},
			ExpectedError: nil,
		},
		{
			TestName: "Get User: jeffguy",
			ID:       uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
			ExpectedResult: &domain.User{
				ID:             uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
				Username:       "anniegirl",
				Email:          "annie@gmail.com",
				HashedPassword: "anniepassword",
				CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
			},
			ExpectedError: nil,
		},
		{
			TestName:       "Get User: No uuid",
			ID:             uuid.Nil,
			ExpectedResult: &domain.User{},
			ExpectedError:  domain.ErrInvalidUserUUID,
		},
		{
			TestName:       "Get User: Incorrect uuid",
			ID:             uuid.MustParse("c04688dc-8ef4-48b3-805f-c5f6f4eaa2fe"),
			ExpectedResult: &domain.User{},
			ExpectedError:  ErrNoRecord,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := service.NewUserService(userTestPGRepo)
			user, err := svc.GetOne(test.ID)
			if test.ExpectedError != nil {

				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
				assert.Equal(t, test.ExpectedResult, user)
			} else {
				assert.Nil(t, err)
				assert.Equal(t, test.ExpectedResult, user)
			}
		})
	}

	t.Cleanup(Teardown)
}

func TestGetAllUsers(t *testing.T) {
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
		Username:       "testusername",
		Email:          "test@test.com",
		HashedPassword: "testpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
		Username:       "jeffguy",
		Email:          "jeff@test.com",
		HashedPassword: "jeffpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
		Username:       "anniegirl",
		Email:          "annie@gmail.com",
		HashedPassword: "anniepassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})

	type GetAllUsersTest struct {
		TestName       string
		ExpectedResult []*domain.User
		ExpectedError  error
	}

	tests := []GetAllUsersTest{
		{
			TestName: "Get All Users: Success",
			ExpectedResult: []*domain.User{
				{
					ID:             uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
					Username:       "testusername",
					Email:          "test@test.com",
					HashedPassword: "testpassword",
					CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
					UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				},
				{
					ID:             uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
					Username:       "jeffguy",
					Email:          "jeff@test.com",
					HashedPassword: "jeffpassword",
					CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
					UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				},
				{
					ID:             uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
					Username:       "anniegirl",
					Email:          "annie@gmail.com",
					HashedPassword: "anniepassword",
					CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
					UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o0, time.Local),
				},
			},
			ExpectedError: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := service.NewUserService(userTestPGRepo)
			users, err := svc.GetAll()
			if test.ExpectedError != nil {
				assert.Nil(t, users)
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
				assert.Equal(t, test.ExpectedResult, users)
			}
		})
	}

	t.Cleanup(Teardown)
}

func TestDeleteUser(t *testing.T) {
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
		Username:       "testusername",
		Email:          "test@test.com",
		HashedPassword: "testpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
		Username:       "jeffguy",
		Email:          "jeff@test.com",
		HashedPassword: "jeffpassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})
	testDB.Create(&domain.User{
		ID:             uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
		Username:       "anniegirl",
		Email:          "annie@gmail.com",
		HashedPassword: "anniepassword",
		CreatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
		UpdatedAt:      time.Date(2025, 0o1, 0o1, 0o1, 0o1, 0o1, 0o1, time.Local),
	})

	type DeleteUserTest struct {
		TestName      string
		ID            uuid.UUID
		ExpectedError error
	}

	tests := []DeleteUserTest{
		{
			TestName:      "Delete User: testusername",
			ID:            uuid.MustParse("0b8d19d1-502a-4321-95f2-149af0b23c28"),
			ExpectedError: nil,
		},
		{
			TestName:      "Delete User: jeffguy",
			ID:            uuid.MustParse("ffe8121b-0e7b-4d04-b04b-0f9340b240bc"),
			ExpectedError: nil,
		},
		{
			TestName:      "Delete User: no uuid",
			ID:            uuid.Nil,
			ExpectedError: domain.ErrInvalidUserUUID,
		},
		{
			TestName:      "Delete User: anniegirl",
			ID:            uuid.MustParse("393dabe6-8f60-47a7-b430-875a741121d8"),
			ExpectedError: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.TestName, func(t *testing.T) {
			svc := service.NewUserService(userTestPGRepo)
			err := svc.Delete(test.ID)
			if test.ExpectedError != nil {
				assert.NotNil(t, err)
				assert.EqualError(t, err, test.ExpectedError.Error())
			} else {
				assert.Nil(t, err)
			}
		})
	}

	t.Cleanup(Teardown)
}
