package mailmod

import (
	"time"

	"github.com/erickgreco/startup-backend/shared/money"
)

type QuoteEmailData struct {
	To             string
	ClientName     string
	ReplyTo        string
	SenderName     string
	QuoteNumber    string
	ProjectTitle   string
	PublicURL      string
	Total          money.Amount
	Currency       money.Currency
	ValidUntil     time.Time // * Ya en la zona horaria del freelancer
	PDF            []byte
	Lang           string
	IdempotencyKey string
}
