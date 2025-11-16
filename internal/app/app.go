package app

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	employerAuth "recruitment/internal/handlers/employer/auth"
	"recruitment/internal/handlers/jobs"
	"recruitment/internal/models"
)

type App struct {
	DB     *gorm.DB
	Router *echo.Echo
}

func NewApp(db *gorm.DB, router *echo.Echo) *App {
	return &App{DB: db, Router: router}
}

func (a *App) SetupRoutes() {
	v1 := a.Router.Group("/api/v1")

	v1.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, models.Msg{Message: "Recruitment Project!"})
	})

	jobs.Routes(v1, a.DB)
	employerAuth.Routes(v1, a.DB)
}
