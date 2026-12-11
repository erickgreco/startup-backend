package mailmod

import "context"

type QuoteMailer interface {
	SendQuote(ctx context.Context, email QuoteEmailData) error
}
