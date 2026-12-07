package docsmod

import (
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
)

type QuoteRenderer interface {
	RenderQuote(q *quotesmod.Quote, up *usermod.UserProfile) ([]byte, error)
}
