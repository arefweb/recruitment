package employerAuth

import (
	"os"
	"time"
	repository "recruitment/internal/repositories"
	"recruitment/internal/services/auth"
	
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func Routes(group *echo.Group, db *gorm.DB) {
	employerRepo := repository.NewEmployerRepository(db)
	employerAuthService := auth.NewEmployerAuthService(employerRepo, os.Getenv("JWT_SECRET"), 60*time.Minute)
	employerAuthHandler := NewEmployerAuthHandler(employerAuthService)

	group.POST("/employer/auth/signup", func(c echo.Context) error {
		return employerAuthHandler.SignUpHandler(c, db)
	})

	group.POST("/employer/auth/login", func(c echo.Context) error {
		return employerAuthHandler.LoginHandler(c, db)
	})
}