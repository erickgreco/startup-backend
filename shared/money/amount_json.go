package money

import (
	"encoding/json"
	"fmt"
)

// * Amount -> JSON
// * Se escribe como string ("10.50"), un numero JSON puede perder precision en el cliente
func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String()) //nolint:wrapcheck // json.Marshal de un string no falla, no hay contexto que agregar
}

// * JSON -> Amount
// * Receiver PUNTERO: modifica el valor
// * Solo acepta string. null es error (queda como "" y ParseAmount lo rechaza),
// * para campos opcionales usar *Amount
func (a *Amount) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("unmarshal_amount: %w: %w", ErrInvalidFormat, err)
	}

	parsed, err := ParseAmount(s)
	if err != nil {
		return fmt.Errorf("unmarshal_amount: %w", err)
	}

	*a = parsed

	return nil
}
