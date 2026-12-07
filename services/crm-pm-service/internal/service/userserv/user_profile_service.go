package userserv

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/shared/idgen"
)

type UserProfileService struct {
	repo usermod.UserProfileRepository
}

func NewUserProfileService(repo usermod.UserProfileRepository) *UserProfileService {
	return &UserProfileService{
		repo: repo,
	}
}

// TODO: corregir timezone "Local"
func (s *UserProfileService) CreateUserProfile(ctx context.Context, up *usermod.UserProfile) (*usermod.UserProfile, error) {
	name, lastName, err := validateFullName(up.FirstName, up.LastName)
	if err != nil {
		return nil, fmt.Errorf("user service: create user profile: %w", err)
	}

	validatedEmail, err := validateEmail(up.Email)
	if err != nil {
		return nil, fmt.Errorf("user service: create user profile: %w", err)
	}

	validatedPhoneNumber, err := validatePhoneNumber(up.PhoneNumber)
	if err != nil {
		return nil, fmt.Errorf("user service: create user profile: %w", err)
	}

	timeZone, err := time.LoadLocation("Local")
	if err != nil {
		return nil, fmt.Errorf("user service: create user profile: %w", err)
	}

	if !isValidLanguage(up.Language) {
		return nil, fmt.Errorf("user service: create user profile: %w", domain.ErrInvalidLanguage)
	}

	now := time.Now()

	profile := &usermod.UserProfile{
		ID:              idgen.NewID(),
		FirstName:       name,
		LastName:        lastName,
		Email:           validatedEmail,
		PhoneNumber:     validatedPhoneNumber,
		ProfileImageURL: up.ProfileImageURL,
		BusinessName:    up.BusinessName,
		Industry:        up.Industry,
		LogoURL:         up.LogoURL,
		DefaultCurrency: up.DefaultCurrency,
		Timezone:        timeZone.String(),
		Language:        up.Language,
		WebsiteURL:      up.WebsiteURL,
		CreatedAt:       now,
	}

	created, err := s.repo.CreateUserProfile(ctx, profile)
	if err != nil {
		return nil, fmt.Errorf("user service: create user profile: %w", err)
	}

	return created, nil
}
