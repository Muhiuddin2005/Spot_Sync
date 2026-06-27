package handler

import (
	"net/http"
	"spotsync/dto"
	"spotsync/service"
	"strings"

	"github.com/labstack/echo/v4"
)

// AuthMiddleware validates the JWT token and extracts claims
func AuthMiddleware(jwtService service.JWTService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
					Success: false,
					Message: "Missing authorization header",
				})
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
					Success: false,
					Message: "Invalid authorization header format",
				})
			}

			tokenString := parts[1]
			claims, err := jwtService.ValidateToken(tokenString)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
					Success: false,
					Message: "Invalid or expired token",
					Errors:  err.Error(),
				})
			}

			// Store user context for downstream handlers
			c.Set("user_id", claims.UserID)
			c.Set("role", claims.Role)

			return next(c)
		}
	}
}

// AdminMiddleware ensures the requester has the 'admin' role
// Note: This must be chained AFTER AuthMiddleware
func AdminMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, ok := c.Get("role").(string)
			if !ok || role != "admin" {
				return c.JSON(http.StatusForbidden, dto.ErrorResponse{
					Success: false,
					Message: "Access denied: Admins only",
				})
			}
			return next(c)
		}
	}
}
