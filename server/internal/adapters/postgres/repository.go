// Package postgres to create an adaption to the postgres repository
package postgres

import (
	"errors"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrDatabaseNil = errors.New("database is nill")
	ErrNoRecord    = errors.New("record not found")
)

type PostgresRepository struct {
	db *gorm.DB
}

type PostgresDBCreds struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func NewPostgresRepository(db *gorm.DB) domain.UserRepository {
	db.AutoMigrate(&domain.User{})
	return &PostgresRepository{
		db: db,
	}
}

func (pr *PostgresRepository) Save(user *domain.User) error {
	if pr.db == nil {
		return ErrDatabaseNil
	}
	result := pr.db.Create(&user)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return domain.ErrDataNotUnique
		}

		return result.Error

	}

	if result.RowsAffected != 1 {
		return domain.ErrFailedToCreateUser
	}

	return nil
}

func (pr *PostgresRepository) Find(id uuid.UUID) (*domain.User, error) {
	if pr.db == nil {
		return &domain.User{}, ErrDatabaseNil
	}

	user := domain.User{}

	result := pr.db.First(&user, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return &domain.User{}, ErrNoRecord
		}

		return &domain.User{}, result.Error
	}

	return &user, nil
}

func (pr *PostgresRepository) FindAll() ([]*domain.User, error) {
	if pr.db == nil {
		return []*domain.User{}, ErrDatabaseNil
	}

	users := []*domain.User{}

	result := pr.db.Find(&users)

	if result.Error != nil {
		return []*domain.User{}, result.Error
	}

	return users, nil
}

func (pr *PostgresRepository) Remove(id uuid.UUID) error {
	if pr.db == nil {
		return ErrDatabaseNil
	}

	result := pr.db.Delete(&domain.User{}, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return ErrNoRecord
		}

		return result.Error
	}

	return nil
}
