package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/adarsh-jaiss/zomato/internal/api/repository"
	"github.com/adarsh-jaiss/zomato/internal/api/types/dto"
	"github.com/adarsh-jaiss/zomato/internal/api/types/models"
	"github.com/adarsh-jaiss/zomato/internal/auth"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type IUserAuthInteractor interface {
	CreateUser(ctx context.Context, req dto.User) error
	UserLogin(ctx context.Context, req dto.Login) (string, error)
}

type userAuthInteractor struct {
	repo repository.UserAuth
}

func NewUserAuthInteractor(r repository.UserAuth) IUserAuthInteractor {
	return &userAuthInteractor{
		repo: r,
	}
}

func (u *userAuthInteractor) CreateUser(ctx context.Context, req dto.User) error {
	log := logger.FromContext(ctx)

	_, err := u.repo.FindUserByEmail(ctx, req.Email)
	if err == nil {
		log.Debug("user already exists", zap.String("email", req.Email))
		return utils.NewBadRequestError("email already exists")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		log.Error("failed to check existing user", zap.Error(err))
		return utils.NewInternalServerError()
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		log.Error("failed to hash password", zap.Error(err))
		return utils.NewInternalServerError()
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	err = u.repo.CreateUser(ctx, user)
	if err != nil {
		log.Error("failed to create user", zap.Error(err))
		return utils.NewInternalServerError()
	}

	return nil
}

func (u *userAuthInteractor) UserLogin(ctx context.Context, req dto.Login) (string, error) {
	log := logger.FromContext(ctx)

	user, err := u.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Debug("invalid login attempt - user not found", zap.String("email", req.Email))
			return "", utils.NewUnauthorizedError("invalid email or password")
		}

		log.Error("failed to fetch user", zap.Error(err))
		return "", utils.NewInternalServerError()
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		log.Debug("invalid login attempt - wrong password", zap.String("email", req.Email))
		return "", utils.NewUnauthorizedError("invalid email or password")
	}

	token, err := auth.GenerateToken(user.ID, user.Email, auth.AccessToken)
	if err != nil {
		log.Error("failed to generate access token", zap.Error(err))
		return "", utils.NewInternalServerError()
	}

	return token, nil
}
