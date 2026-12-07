package quotesmod

import (
	"context"

	"github.com/google/uuid"
)

type QuoteRepository interface {
	CreateQuote(ctx context.Context, quote *Quote) (*Quote, error)
	CreateQuoteForLead(ctx context.Context, quote *Quote) (*Quote, error)
	GetQuoteByID(ctx context.Context, id uuid.UUID) (*Quote, error)
	UpdateQuote(ctx context.Context, quote *Quote) (*Quote, error)
	DeleteQuote(ctx context.Context, id uuid.UUID) error
}

type QuoteService interface {
	CreateManualQuote(ctx context.Context, quote *Quote) (*Quote, error)
	CreateQuoteFromLead(ctx context.Context, leadID uuid.UUID, quote *Quote) (*Quote, error)
	GetQuoteByID(ctx context.Context, id uuid.UUID) (*Quote, error)
	UpdateQuote(ctx context.Context, quoteID uuid.UUID, newQuote *Quote) (*Quote, error)
	DeleteQuote(ctx context.Context, id uuid.UUID) error
}
