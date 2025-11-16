package middleware

import (
	"context"
	"github.com/labstack/echo/v4"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"recruitment/internal/services/auth"
)

type UserIDKeyType string

const UserIDKey UserIDKeyType = "userID"

func AuthMiddleware(authService *auth.EmployerAuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Extract token from Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authorization header required")
			}

			// Check Bearer token format
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid authorization format")
			}

			tokenString := parts[1]

			// Validate the token
			claims, err := authService.ValidateToken(tokenString)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid or expired token")
			}

			// Extract user ID from claims
			userIDStr, ok := claims["sub"].(string)
			if !ok {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token claims")
			}

			// userID, err := uuid.Parse(userIDStr)
			// if err != nil {
			// 	return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user ID in token")
			// }

			// Add user ID to request context
			ctx := context.WithValue(c.Request().Context(), UserIDKey, userIDStr)

			// Call the next handler with the enhanced context
			c.SetRequest(c.Request().WithContext(ctx))
			return next(c)
		}
	}
}

// GetUserID retrieves the user ID from the request context
func GetUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	return userID, ok
}
