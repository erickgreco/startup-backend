package dto

import (
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateQuoteRequest struct {
	ClientName                   string        `json:"client_name" binding:"required"`
	ClientBusiness               *string       `json:"client_business,omitempty"`
	ClientEmail                  string        `json:"client_email" binding:"required,email"`
	ClientPhone                  string        `json:"client_phone_number" binding:"required"`
	ProjectTitle                 string        `json:"project_title" binding:"required"`
	ProjectDescription           string        `json:"project_description" binding:"required"`
	ProjectResume                *string       `json:"project_resume,omitempty"`
	ProjectEstimatedDurationDays int32         `json:"project_estimated_duration_days" binding:"required,gt=0"`
	FunctionalityExample         *string       `json:"functionality_example,omitempty"`
	Items                        []ItemRequest `json:"items" binding:"required,dive"`
	PaymentMethod                string        `json:"payment_method" binding:"required"`
	Currency                     string        `json:"currency" binding:"required"`
	Notes                        *string       `json:"notes,omitempty"`
}

func (r CreateQuoteRequest) ToDomain() (*quotesmod.Quote, error) {
	cur, err := money.ParseCurrency(r.Currency)
	if err != nil {
		return nil, fmt.Errorf("dto: %w: %w", domain.ErrInvalidCurrency, err)
	}

	payMethod := quotesmod.PayMethod(r.PaymentMethod)
	if !payMethod.IsValid() {
		return nil, fmt.Errorf("dto: %w: %q", domain.ErrInvalidPaymentMethod, r.PaymentMethod)
	}

	items := make([]quotesmod.Item, len(r.Items))
	for i, item := range r.Items {
		iDom, err := item.itemToDomain()
		if err != nil {
			return nil, fmt.Errorf("dto: items[%d]: %w", i, err)
		}

		items[i] = *iDom
	}

	return &quotesmod.Quote{
		ClientName:                   r.ClientName,
		ClientBusiness:               r.ClientBusiness,
		ClientEmail:                  r.ClientEmail,
		ClientPhone:                  r.ClientPhone,
		ProjectTitle:                 r.ProjectTitle,
		ProjectDescription:           r.ProjectDescription,
		ProjectResume:                r.ProjectResume,
		ProjectEstimatedDurationDays: r.ProjectEstimatedDurationDays,
		FunctionalityExample:         r.FunctionalityExample,
		Items:                        items,
		PaymentMethod:                payMethod,
		Currency:                     cur,
		Notes:                        r.Notes,
		// ** Los llena el service o la db
		ID:          uuid.Nil,
		LeadID:      nil,
		QuoteNumber: "",
		Status:      "",
		CreatedAt:   time.Time{},
		ValidUntil:  nil,
		SentAt:      nil,
		AcceptedAt:  nil,
		RejectedAt:  nil,
		Subtotal:    money.Amount{},
		Total:       money.Amount{},
		UpdatedAt:   time.Time{},
	}, nil
}

type ItemRequest struct {
	Description string `json:"description" binding:"required"`
	Quantity    string `json:"quantity" binding:"required"`
	Unit        string `json:"unit" binding:"required"`
	UnitPrice   string `json:"unit_price" binding:"required"`
}

func (i ItemRequest) itemToDomain() (*quotesmod.Item, error) {
	qty, err := decimal.NewFromString(i.Quantity)
	if err != nil {
		return nil, fmt.Errorf("dto: %w: %w", domain.ErrInvalidQuantity, err)
	}

	price, err := money.ParseAmount(i.UnitPrice)
	if err != nil {
		return nil, fmt.Errorf("dto: %w: %w", domain.ErrInvalidUnitPrice, err)
	}

	return &quotesmod.Item{
		Description: i.Description,
		Quantity:    qty,
		Unit:        i.Unit,
		UnitPrice:   price,
		// ** Los llena el service o la db
		ID:        uuid.Nil,
		QuoteID:   uuid.Nil,
		SubTotal:  money.Amount{},
		SortOrder: 0,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}, nil
}
