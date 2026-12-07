package quotesmod

import (
	"time"

	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Item struct {
	ID          uuid.UUID
	QuoteID     uuid.UUID
	Description string
	Quantity    decimal.Decimal
	Unit        string
	UnitPrice   money.Amount
	SubTotal    money.Amount
	SortOrder   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// * Limites de quote_items.quantity: DECIMAL(10, 2)
const (
	maxQuantityDecimals  = 2
	maxQuantityIntDigits = 8
)

var maxQuantity = decimal.New(99_999_999_99, -maxQuantityDecimals)

// * Mayor a 0, maximo 2 decimales y 99,999,999.99
func IsValidQuantity(q decimal.Decimal) bool {
	// * El exponente se revisa antes de comparar, uno enorme (1e100000000) ocuparia la CPU
	exp := q.Exponent()
	if exp < -maxQuantityDecimals || exp > maxQuantityIntDigits {
		return false
	}

	return q.IsPositive() && q.LessThanOrEqual(maxQuantity)
}
