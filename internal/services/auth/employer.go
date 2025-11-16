package auth

import (
	"errors"
	"recruitment/internal/models"
	repository "recruitment/internal/repositories"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrExpiredToken       = errors.New("token has expired")
	ErrEmailInUse         = errors.New("email already in use")
)

type EmployerAuthService struct {
	employerRepo   *repository.EmployerRepository
	jwtSecret      []byte
	accessTokenTTL time.Duration
}

func NewEmployerAuthService(
	employerRepo *repository.EmployerRepository,
	jwtSecret string,
	accessTokenTTL time.Duration,
) *EmployerAuthService {
	return &EmployerAuthService{
		employerRepo:   employerRepo,
		jwtSecret:      []byte(jwtSecret),
		accessTokenTTL: accessTokenTTL,
	}
}

func (s *EmployerAuthService) Signup(
	email string,
	password string,
	name string,
	size int,
	description string,
) (*models.Employer, error) {
	_, err := s.employerRepo.GetEmployerByEmail(email)
	if err == nil {
		return nil, ErrEmailInUse
	}

	// if error is not of type "not found" we don't accept it
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	employer, err := s.employerRepo.CreateEmployer(
		email,
		hashedPassword,
		name,
		size,
		description,
	)
	if err != nil {
		return nil, err
	}

	return employer, nil
}



// Login authenticates a user and returns an access token
func (s *EmployerAuthService) Login(email, password string) (string, error) {
    // Get the user from the database
    employer, err := s.employerRepo.GetEmployerByEmail(email)
    if err != nil {
        return "", ErrInvalidCredentials
    }

    // Verify the password
    if err := VerifyPassword(employer.Password, password); err != nil {
        return "", ErrInvalidCredentials
    }

    // Generate an access token
    token, err := s.GenerateAccessToken(employer)
    if err != nil {
        return "", err
    }

    return token, nil
}