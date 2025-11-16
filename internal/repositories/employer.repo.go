package repository

import (
	"recruitment/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EmployerRepository struct {
	db *gorm.DB
}

func NewEmployerRepository(db *gorm.DB) *EmployerRepository {
	return &EmployerRepository{db: db}
}

func (r *EmployerRepository) CreateEmployer(
	email string,
	password string,
	name string,
	size int,
	description string,
) (*models.Employer, error) {
	t := time.Now()
	employer := &models.Employer{
		Name:        name,
		Size:        size,
		Description: description,
		Email:       email,
		Password:    password,
		CreatedAt:   &t,
	}

	// INSERT INTO employer (email, password , ...) VALUES ();
	result := r.db.Create(&employer)
	if result.Error != nil {
		return nil, result.Error
	}

	return employer, nil
}

func (r *EmployerRepository) GetEmployerByEmail(email string) (*models.Employer, error) {
	var employer models.Employer
	result := r.db.Where("email = ?", email).First(&employer)

	if result.Error != nil {
		return nil, result.Error
	}

	return &employer, nil
}

func (r *EmployerRepository) GetEmployerByID(id uuid.UUID) (*models.Employer, error) {
	var employer models.Employer
	result := r.db.Where("employer_id = ?", id).First(&employer)

	if result.Error != nil {
		return nil, result.Error
	}

	return &employer, nil
}
