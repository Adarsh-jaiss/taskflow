package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// type APIResponse struct {
// 	Success bool      `json:"success"`
// 	Data    any       `json:"data"`
// 	Error   *APIError `json:"error"`
// }

type SuccessResponse struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data"`
}

type ErrorResponse struct {
	Success bool      `json:"success" example:"false"`
	Error   *APIError `json:"error"`
}

type APIError struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func JSONSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, SuccessResponse{
		Success: true,
		Data:    data,
	})
}

func JSONError(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

type validationErrorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields"`
}

func JSONValidationError(c *gin.Context, fields map[string]string) {
	c.JSON(http.StatusBadRequest, validationErrorBody{
		Error:  "validation failed",
		Fields: fields,
	})
}

func JSONFromHTTPError(c *gin.Context, httpErr *HTTPError) {
	c.JSON(httpErr.Status, ErrorResponse{
		Success: false,
		Error:   httpErr.Err,
	})
}
