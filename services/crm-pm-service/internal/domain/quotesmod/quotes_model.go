package quotesmod

import (
	"time"

	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
)

type Quote struct {
	ID                           uuid.UUID
	LeadID                       *uuid.UUID
	QuoteNumber                  string
	ClientName                   string
	ClientBusiness               *string
	ClientEmail                  string
	ClientPhone                  string
	ProjectTitle                 string
	ProjectDescription           string
	ProjectResume                *string
	ProjectEstimatedDurationDays int32
	FunctionalityExample         *string
	Items                        []Item
	PaymentMethod                PayMethod
	Status                       Status
	CreatedAt                    time.Time
	ValidUntil                   *time.Time
	SentAt                       *time.Time
	AcceptedAt                   *time.Time
	RejectedAt                   *time.Time
	Subtotal                     money.Amount
	Total                        money.Amount
	Currency                     money.Currency
	Notes                        *string
	UpdatedAt                    time.Time
}
