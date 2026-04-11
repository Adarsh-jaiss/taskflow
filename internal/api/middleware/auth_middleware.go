package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/adarsh-jaiss/zomato/internal/auth"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	"go.uber.org/zap"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		log := logger.FromContext(ctx)

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Debug("missing authorization header")
			utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("missing authorization header"))
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			log.Debug("invalid authorization format")
			utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("invalid authorization format"))
			c.Abort()
			return
		}

		tokenStr := parts[1]

		claims, err := auth.ValidateToken(ctx, tokenStr, auth.AccessToken)
		if err != nil {
			log.Debug("invalid token", zap.Error(err))
			utils.JSONFromHTTPError(c, utils.NewUnauthorizedError("invalid or expired token"))
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email",claims.Email)
		c.Set("token_type", claims.Type)
		
		c.Next()
	}
}