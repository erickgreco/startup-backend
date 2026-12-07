package usersrep

import (
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
)

func userProfileDomainToGen(up *usermod.UserProfile) sqlgen.CreateUserProfileParams {
	return sqlgen.CreateUserProfileParams{
		ID:              up.ID,
		FirstName:       up.FirstName,
		LastName:        up.LastName,
		Email:           up.Email,
		PhoneNumber:     up.PhoneNumber,
		ProfileImageUrl: up.ProfileImageURL,
		BusinessName:    up.BusinessName,
		Industry:        up.Industry,
		LogoUrl:         up.LogoURL,
		DefaultCurrency: up.DefaultCurrency,
		Timezone:        up.Timezone,
		Language:        up.Language,
		WebsiteUrl:      up.WebsiteURL,
		CreatedAt:       up.CreatedAt,
	}
}

func genToUserProfileDomain(row sqlgen.UserProfile) *usermod.UserProfile {
	return &usermod.UserProfile{
		ID:              row.ID,
		FirstName:       row.FirstName,
		LastName:        row.LastName,
		Email:           row.Email,
		PhoneNumber:     row.PhoneNumber,
		ProfileImageURL: row.ProfileImageUrl,
		BusinessName:    row.BusinessName,
		Industry:        row.Industry,
		LogoURL:         row.LogoUrl,
		DefaultCurrency: row.DefaultCurrency,
		Timezone:        row.Timezone,
		Language:        row.Language,
		WebsiteURL:      row.WebsiteUrl,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}
