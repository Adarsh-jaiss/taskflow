package controllers

import (
	"github.com/adarsh-jaiss/zomato/internal/api/service"
	"github.com/adarsh-jaiss/zomato/internal/api/types/dto"
	"github.com/adarsh-jaiss/zomato/pkg/logger"
	"github.com/adarsh-jaiss/zomato/pkg/utils"
	appvalidator "github.com/adarsh-jaiss/zomato/pkg/validator"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type UserAuthController struct {
	IAuthInteractor service.IUserAuthInteractor
}

func NewUserAuthController(u service.IUserAuthInteractor) *UserAuthController {
	return &UserAuthController{
		IAuthInteractor: u,
	}
}

// RegisterUser godoc
// @Summary Register a new user
// @Description Register a new user with name, email, and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.User true "User registration payload"
// @Success 201 {object} utils.SuccessResponse "user registered successfully"
// @Failure 400 {object} utils.ErrorResponse "validation error"
// @Failure 500 {object} utils.ErrorResponse "internal server error"
// @Router /v1/auth/register [post]
func (u *UserAuthController) RegisterUser(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)
	var user dto.User
	if err := c.ShouldBindJSON(&user); err != nil {
		log.Error("invalid request body", zap.Error(err))
		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}
		utils.JSONValidationError(c, fields)
		return
	}

	err := u.IAuthInteractor.CreateUser(ctx, user)
	if err != nil {
		log.Error("failed to register user", zap.Error(err))

		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}
		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 201, gin.H{
		"message": "user registered successfully",
	})

}

// LoginUser godoc
// @Summary Login user
// @Description Authenticate user and return access token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.Login true "Login payload"
// @Success 200 {object} utils.SuccessResponse "returns access token"
// @Failure 400 {object} utils.ErrorResponse "validation error"
// @Failure 401 {object} utils.ErrorResponse "invalid credentials"
// @Failure 500 {object} utils.ErrorResponse "internal server error"
// @Router /v1/auth/login [post]
func (u *UserAuthController) LoginUser(c *gin.Context) {
	ctx := c.Request.Context()
	log := logger.FromContext(ctx)

	var req dto.Login
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Error("invalid request body", zap.Error(err))

		fields := appvalidator.FieldErrors(err)
		if len(fields) == 0 {
			fields = map[string]string{"body": "invalid JSON"}
		}

		utils.JSONValidationError(c, fields)
		return
	}

	token, err := u.IAuthInteractor.UserLogin(ctx, req)
	if err != nil {
		log.Error("login failed", zap.Error(err))

		// Handle structured HTTP errors
		if httpErr, ok := err.(*utils.HTTPError); ok {
			utils.JSONFromHTTPError(c, httpErr)
			return
		}

		utils.JSONError(c, 500, "INTERNAL_SERVER_ERROR", "Something went wrong")
		return
	}

	utils.JSONSuccess(c, 200, gin.H{
		"access_token": token,
	})
}