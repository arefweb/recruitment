package jobs

import (
	"net/http"
	"recruitment/internal/models"
	"strconv"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func JobsDetailHandler(c echo.Context, db *gorm.DB) error {
	id := c.Param("id")
	idNum, err := strconv.Atoi(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	var job models.Job
	result := db.Where(&models.Job{JobID: &idNum}).First(&job)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Job not found"})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": result.Error.Error()})
	}

	return c.JSON(http.StatusOK, job)
}
