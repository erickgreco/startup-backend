package money

import (
	"database/sql/driver"
	"fmt"
)

// * Amount -> BIGINT(centavos) al ESCRIBIR, pgx lo llama solo
func (a Amount) Value() (driver.Value, error) { //nolint:unparam // driver.Valuer exige devolver error
	return a.minor, nil
}

// * BIGINT(centavos) -> Amount al LEER, pgx lo llama solo
// * Receiver PUNTERO: modifica el valor; con receiver de valor se perderia
// * NULL es error, un monto desconocido no es $0.00. Para columnas nullable usar *Amount
func (a *Amount) Scan(src any) error {
	minor, ok := src.(int64)
	if !ok {
		return fmt.Errorf("cannot_scan %T into_amount", src)
	}

	a.minor = minor

	return nil
}
