package money

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

// ! Solo agregar monedas de 2 decimales, Amount asume 100 unidades menores por unidad mayor
// ! (JPY usa 0 y KWD usa 3)
const (
	codeMXN = "MXN"
	codeUSD = "USD"
)

// * Moneda soportada (ISO 4217)
// * El valor cero no es una moneda valida y no se puede guardar en db
type Currency struct {
	code string
}

var (
	MXN = Currency{code: codeMXN}
	USD = Currency{code: codeUSD}
)

// * No distingue mayusculas, siempre guarda el codigo en mayusculas
func ParseCurrency(code string) (Currency, error) {
	// * Los codigos ISO 4217 son de 3 letras, evita devolver entradas enormes en el error
	if len(code) != 3 {
		return Currency{}, fmt.Errorf("parse_currency: %w", ErrInvalidCurrency)
	}

	switch upper := strings.ToUpper(code); upper {
	case codeMXN, codeUSD:
		return Currency{code: upper}, nil
	default:
		return Currency{}, fmt.Errorf("parse_currency: %q: %w", code, ErrInvalidCurrency)
	}
}

func (c Currency) String() string {
	return c.code
}

// * Currency -> VARCHAR(3) al ESCRIBIR, pgx lo llama solo
func (c Currency) Value() (driver.Value, error) {
	if c.code == "" {
		return nil, fmt.Errorf("currency_value: empty_currency: %w", ErrInvalidCurrency)
	}

	return c.code, nil
}

// * VARCHAR(3) -> Currency al LEER, pgx lo llama solo
// * Receiver PUNTERO: modifica el valor; con receiver de valor se perderia
func (c *Currency) Scan(src any) error {
	s, ok := src.(string)
	if !ok {
		return fmt.Errorf("cannot_scan %T into_currency", src)
	}

	parsed, err := ParseCurrency(s)
	if err != nil {
		return fmt.Errorf("scan_currency: %w", err)
	}

	*c = parsed

	return nil
}
