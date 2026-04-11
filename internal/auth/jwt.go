package auth

import (
	"context"
	"time"

	"github.com/adarsh-jaiss/zomato/pkg/config"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

type CustomClaims struct {
	UserID string    `json:"user_id"`
	Email  string    `json:"email"`
	Type   TokenType `json:"type"`
	jwt.RegisteredClaims
}

func GenerateToken(userID, email string, ttype TokenType) (string, error) {
	cfg := config.Get()
	var secret string

	switch ttype {
	case AccessToken:
		secret = cfg.JWTAccessTokenSecret
	case RefreshToken:
		secret = cfg.JWTRefreshTokenSecret
	default:
		return "", utils.NewUnauthorizedError("invalid token type")
	}
	exp :=  time.Now().Add(time.Hour * 24)
	if ttype == RefreshToken {
		exp = time.Now().Add(time.Hour * 24 * 7)
	}

	claims := CustomClaims{
		UserID: userID,
		Type:   ttype,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    "taskflow",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(ctx context.Context, tokenStr string, ttype TokenType) (*CustomClaims, error) {

	log := logger.FromContext(ctx)
	cfg := config.Get()

	var secret string
	switch ttype {
	case AccessToken:
		secret = cfg.JWTAccessTokenSecret
	case RefreshToken:
		secret = cfg.JWTRefreshTokenSecret
	default:
		return nil, utils.NewUnauthorizedError("invalid token type")
	}

	var claims CustomClaims

	token, err := jwt.ParseWithClaims(
		tokenStr,
		&claims,
		func(t *jwt.Token) (interface{}, error) {

			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				log.Warn("unexpected signing method",
					zap.String("alg", t.Method.Alg()),
				)
				return nil, utils.NewUnauthorizedError("unexpected signing method")
			}

			return []byte(secret), nil
		},
	)
	if err != nil {
		log.Warn("token parsing failed", zap.Error(err))
		return nil, err
	}

	if !token.Valid {
		return nil, utils.NewUnauthorizedError("invalid token")
	}

	if claims.Type != ttype {
		log.Warn("token type mismatch",
			zap.String("expected", string(ttype)),
			zap.String("received", string(claims.Type)),
		)
		return nil, utils.NewUnauthorizedError("invalid token type")
	}

	return &claims, nil
}
