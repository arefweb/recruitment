package main

import (
	"github.com/labstack/echo/v4"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"recruitment/internal/app"
	"recruitment/internal/config"
)

func main() {
	cfg := config.Load()
	db, err := gorm.Open(postgres.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	e := echo.New()

	a := app.NewApp(db, e)

	a.SetupRoutes()

	e.Logger.Fatal(e.Start(":5892"))
}
