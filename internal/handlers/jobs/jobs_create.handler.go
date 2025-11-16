package jobs

import (
	"fmt"
	"net/http"
	"recruitment/internal/models"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type JobInput struct {
		Title       string `json:"title" validate:"required"`
		Location    string `json:"location" validate:"required"`
		Description string `json:"description"`
		Tags        []int  `json:"tags,omitempty"`
	}

func JobsCreateHandler(c echo.Context, db *gorm.DB) error {
	var input JobInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid input")
	}

	// Start a new transaction
	tx := db.Begin() // This starts the transaction
	if tx.Error != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to start transaction")
	}

	// Create the job
	t := time.Now()
	job := models.Job{
		Title:       input.Title,
		Location:    input.Location,
		Description: input.Description,
		CreatedAt:   &t,
	}

	if err := tx.Create(&job).Error; err != nil {
		tx.Rollback() // Rollback if job creation fails
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to create job")
	}

	// If there are tags, associate them with the job
	if len(input.Tags) > 0 {
		for _, tagID := range input.Tags {
			var tag models.Tag
			if err := tx.First(&tag, tagID).Error; err != nil {
				tx.Rollback()
				return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("Tag with ID %d not found", tagID))
			}

			// Create a record in the JobTag table
			jobTag := models.JobTag{
				JobID: *job.JobID, // JobID is the ID of the created job
				TagID: tag.TagID,
			}
			if err := tx.Create(&jobTag).Error; err != nil {
				tx.Rollback()
				return echo.NewHTTPError(http.StatusInternalServerError, "Failed to associate tag with job")
			}
		}
	}

	// Commit the transaction if everything is successful
	if err := tx.Commit().Error; err != nil {
		tx.Rollback() // Rollback if commit fails
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to commit transaction")
	}

	// Return the created job
	return c.JSON(http.StatusCreated, job)
}
