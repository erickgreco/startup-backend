package usermod

import (
	"time"

	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
)

type UserProfile struct {
	ID              uuid.UUID
	FirstName       string
	LastName        string
	Email           string
	PhoneNumber     string
	ProfileImageURL *string
	BusinessName    *string
	Industry        string
	LogoURL         *string
	DefaultCurrency money.Currency
	Timezone        string
	Language        string
	WebsiteURL      *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
