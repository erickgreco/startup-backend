package money

import (
	"encoding/json"
	"fmt"
)

// * Currency -> JSON ("MXN")
func (c Currency) MarshalJSON() ([]byte, error) {
	if c.code == "" {
		return nil, fmt.Errorf("marshal_currency: empty_currency: %w", ErrInvalidCurrency)
	}

	return json.Marshal(c.code) //nolint:wrapcheck // json.Marshal de un string no falla, no hay contexto que agregar
}

// * JSON -> Currency
// * Receiver PUNTERO: modifica el valor
// * Solo acepta string. null es error, para campos opcionales usar *Currency
func (c *Currency) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("unmarshal_currency: %w: %w", ErrInvalidCurrency, err)
	}

	parsed, err := ParseCurrency(s)
	if err != nil {
		return fmt.Errorf("unmarshal_currency: %w", err)
	}

	*c = parsed

	return nil
}
