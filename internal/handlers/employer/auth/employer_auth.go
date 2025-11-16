package employerAuth

import (
	"errors"
	"net/http"
	"time"

	"recruitment/internal/services/auth"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type EmployerAuthHandler struct {
	employerAuthService *auth.EmployerAuthService
}

func NewEmployerAuthHandler(employerAuthService *auth.EmployerAuthService) *EmployerAuthHandler {
	return &EmployerAuthHandler{
		employerAuthService: employerAuthService,
	}
}

type SignUpInput struct {
	EmployerID  *int       `json:"id,omitempty"`
	Name        string     `json:"name" validate:"required"`
	Size        *int       `json:"size" validate:"required"`
	Description string     `json:"description" validate:"required"`
	Email       string     `json:"email" validate:"required"`
	Password    string     `json:"password" validate:"required"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
}

type SignUpResponse struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

func (h *EmployerAuthHandler) SignUpHandler(c echo.Context, db *gorm.DB) error {
	var input SignUpInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}

	if input.Email == "" ||
		input.Password == "" ||
		input.Name == "" ||
		input.Size == nil ||
		input.Description == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Please provide all required fields")
	}

	employer, err := h.employerAuthService.Signup(
		input.Email,
		input.Password,
		input.Name,
		*input.Size,
		input.Description,
	)
	if err != nil {
		if errors.Is(err, auth.ErrEmailInUse) {
			return echo.NewHTTPError(http.StatusConflict, "Email already in use")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Error creating user")
	}

	response := SignUpResponse{
		ID:       *employer.EmployerID,
		Email:    employer.Email,
		Username: employer.Name,
	}

	return c.JSON(http.StatusCreated, response)
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
    Token string `json:"token"`
}

func (h *EmployerAuthHandler) LoginHandler(c echo.Context, db *gorm.DB) error {
	var input LoginInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}

	if input.Email == "" || input.Password == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Please provide all fields")
	}

	token, err := h.employerAuthService.Login(input.Email, input.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Credentials")
		} else {
			return echo.NewHTTPError(http.StatusInternalServerError, "Internal Server Error")
		}
	}

	response := LoginResponse{Token: token}
	return c.JSON(http.StatusOK, response)
}
