package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"go.uber.org/zap"
)

type UserAuth interface {
	FindUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, user models.User) error
}

var _ UserAuth = (*UserAuthentication)(nil)

type UserAuthentication struct {
	DB *sql.DB
}

func NewUserAuthentication(db *sql.DB) *UserAuthentication {
	return &UserAuthentication{
		DB: db,
	}
}

func (u *UserAuthentication) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	log := logger.FromContext(ctx)

	query := `
		SELECT id, name, email, password
		FROM users
		WHERE email = $1
	`

	var user models.User

	err := u.DB.QueryRowContext(ctx, query, email).
		Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil {
		if err == sql.ErrNoRows {
			log.Debug("user not found", zap.String("email", email))
			return nil, sql.ErrNoRows
		}

		log.Error("failed to query user by email", zap.Error(err))
		return nil, err
	}

	return &user, nil
}

func (u *UserAuthentication) CreateUser(ctx context.Context, user models.User) error {
	log := logger.FromContext(ctx)

	query := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3);`

	res, err := u.DB.ExecContext(ctx, query, user.Name, user.Email, user.Password)
	if err != nil {
		log.Error("failed to create user", zap.Error(err))
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		log.Error("failed to fetch rows affected", zap.Error(err))
		return err
	}

	if rows == 0 {
		log.Error("no rows inserted")
		return fmt.Errorf("failed to create user")
	}

	return nil
}
