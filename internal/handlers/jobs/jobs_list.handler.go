package jobs

import (
	"net/http"
	"recruitment/internal/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func JobsListHandler(c echo.Context, db *gorm.DB) error {
	var jobs []models.Job
	result := db.Find(&jobs)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	return c.JSON(http.StatusOK, jobs)
}
