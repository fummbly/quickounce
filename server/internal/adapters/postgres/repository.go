// Package postgres to create an adaption to the postgres repository
package postgres

import (
	"fmt"
	"log"

	"github.com/fummbly/quickounce/internal/domain"
	"github.com/fummbly/quickounce/internal/errors"
	"github.com/google/uuid"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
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

func NewPostgresRepository(creds *PostgresDBCreds) *PostgresRepository {
	conn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		creds.Host,
		creds.Port,
		creds.User,
		creds.DBName,
		creds.Password,
	)

	db, err := gorm.Open("postgres", conn)
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&domain.User{})

	return &PostgresRepository{
		db: db,
	}
}

func (p *PostgresRepository) CreateUser(user domain.User) error {
	if user.Username == "" || user.Email == "" || user.HashedPassword == "" || user.ID == uuid.Nil {
		return errors.ErrInvalidUserCredentials
	}

	req := p.db.Create(&user)
	if req.RowsAffected == 0 {
		log.Fatalf("Failed to create user: %v", req.Error)
		return errors.ErrFailedToCreateUser
	}

	return nil
}
