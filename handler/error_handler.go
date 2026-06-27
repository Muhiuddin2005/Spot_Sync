package handler

import (
	"net/http"
	"spotsync/dto"

	"github.com/labstack/echo/v4"
)

// CustomHTTPErrorHandler intercepts all errors and formats them into the standard JSON response
func CustomHTTPErrorHandler(err error, c echo.Context) {
	// Default to 500 Internal Server Error
	code := http.StatusInternalServerError
	message := "Internal server error"
	var errorDetails string

	// Check if it's an Echo HTTP error (e.g., thrown by c.Bind or custom aborts)
	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		message = http.StatusText(code)

		// If the error message is a string, capture it as details
		if str, ok := he.Message.(string); ok {
			errorDetails = str
		} else {
			errorDetails = err.Error()
		}
	} else {
		// Hide raw GORM/Internal errors in production, but we log them here for debugging
		c.Logger().Error(err)
	}

	// Prevent sending responses if the connection was already committed
	if !c.Response().Committed {
		c.JSON(code, dto.ErrorResponse{
			Success: false,
			Message: message,
			Errors:  errorDetails,
		})
	}
}
