package jobs

import (
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	middleware "recruitment/internal/middleware/auth"
	repository "recruitment/internal/repositories"
	"recruitment/internal/services/auth"
)

func Routes(group *echo.Group, db *gorm.DB) {

	group.GET("/jobs", func(c echo.Context) error {
		return JobsListHandler(c, db)
	})

	group.GET("/jobs/:id", func(c echo.Context) error {	
		return JobsDetailHandler(c, db)
	})

	employerRepo := repository.NewEmployerRepository(db)
	employerAuthService := auth.NewEmployerAuthService(employerRepo, os.Getenv("JWT_SECRET"), 60*time.Minute)

	protected := group.Group("")
	protected.Use(middleware.AuthMiddleware(employerAuthService))

	protected.POST("/jobs", func(c echo.Context) error {
		return JobsCreateHandler(c, db)
	})
}
