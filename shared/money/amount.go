package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	// * Todas las monedas soportadas usan 2 decimales (ver currency.go)
	minorDigits   = 2
	minorPerMajor = 100

	// * Monto maximo aceptado por ParseAmount: 999,999,999.99
	maxParsedMinor = 99_999_999_999

	// * Evita recorrer (o devolver en el error) entradas enormes
	maxInputLen = 32

	// * Limites del factor en Mul, evitan expandir exponentes enormes (1e100000000)
	maxFactorIntDigits = 19
	maxFactorDecimals  = 18
)

/*
Representa un monto en la unidad monetaria menor (1050 = $10.50), sin moneda
El valor cero es valido y representa $0.00. El campo es privado: solo se crea
con ParseAmount, FromMinor o Scan, por lo que nunca tiene fracciones de centavo
No detecta mezclas de monedas, eso lo cuida quien contiene el monto
*/
type Amount struct {
	minor int64
}

// * No aplica el monto maximo, es para valores que ya son de confianza (db, pasarelas de pago)
func FromMinor(minor int64) Amount {
	return Amount{minor: minor}
}

/*
Convierte un string en unidad mayor ("10", "10.5", "10.50", "-10.50") a Amount
No acepta notacion cientifica, separador de miles, espacios ni signo "+"
*/
func ParseAmount(s string) (Amount, error) {
	if len(s) > maxInputLen {
		return Amount{}, fmt.Errorf("parse_amount: input_too_long: %w", ErrInvalidFormat)
	}

	unsigned, negative := strings.CutPrefix(s, "-")
	intPart, decPart, hasPoint := strings.Cut(unsigned, ".")

	if !isDigits(intPart) || (hasPoint && !isDigits(decPart)) {
		return Amount{}, fmt.Errorf("parse_amount: %q: %w", s, ErrInvalidFormat)
	}

	if len(decPart) > minorDigits {
		return Amount{}, fmt.Errorf("parse_amount: %q: %w", s, ErrTooManyDecimals)
	}

	// * "10" -> "1000", "10.5" -> "1050", se parsea directo en centavos
	padded := intPart + decPart + strings.Repeat("0", minorDigits-len(decPart))

	minor, err := strconv.ParseInt(padded, 10, 64)
	if err != nil {
		// * Ya se valido que son digitos, lo unico que puede fallar es el rango
		return Amount{}, fmt.Errorf("parse_amount: %q: %w", s, ErrOutOfRange)
	}

	if minor > maxParsedMinor {
		return Amount{}, fmt.Errorf("parse_amount: %q: %w", s, ErrOutOfRange)
	}

	if negative {
		minor = -minor
	}

	return Amount{minor: minor}, nil
}

// * Unidad menor (centavos)
func (a Amount) Minor() int64 {
	return a.minor
}

func (a Amount) IsZero() bool {
	return a.minor == 0
}

func (a Amount) IsPositive() bool {
	return a.minor > 0
}

func (a Amount) Add(b Amount) (Amount, error) {
	if (b.minor > 0 && a.minor > math.MaxInt64-b.minor) ||
		(b.minor < 0 && a.minor < math.MinInt64-b.minor) {
		return Amount{}, fmt.Errorf("add_amount: %w", ErrOutOfRange)
	}

	return Amount{minor: a.minor + b.minor}, nil
}

// * Redondea a centavos (mitad alejandose de cero), igual que NUMERIC::BIGINT en Postgres
// * Al redondear aqui, la suma de las lineas siempre coincide con el total
func (a Amount) Mul(factor decimal.Decimal) (Amount, error) {
	// * Debe ir antes de los limites: 0e100000000 tambien es cero
	if a.IsZero() || factor.IsZero() {
		return Amount{}, nil
	}

	exp := int(factor.Exponent())

	if exp < -maxFactorDecimals {
		return Amount{}, fmt.Errorf("mul_amount: %w", ErrTooManyDecimals)
	}

	if factor.NumDigits()+exp > maxFactorIntDigits {
		return Amount{}, fmt.Errorf("mul_amount: %w", ErrOutOfRange)
	}

	product := decimal.NewFromInt(a.minor).Mul(factor).Round(0).BigInt()
	if !product.IsInt64() {
		return Amount{}, fmt.Errorf("mul_amount: %w", ErrOutOfRange)
	}

	return Amount{minor: product.Int64()}, nil
}

// * Devuelve el monto con 2 decimales fijos, sin moneda ni separador de miles
func (a Amount) String() string {
	major, cents := a.minor/minorPerMajor, a.minor%minorPerMajor

	// * El signo se escribe aparte: -0.50 tiene parte mayor 0 y lo perderia
	sign := ""
	if a.minor < 0 {
		sign, major, cents = "-", -major, -cents
	}

	return fmt.Sprintf("%s%d.%02d", sign, major, cents)
}

// * Al menos un digito y solo ASCII 0-9
func isDigits(s string) bool {
	if s == "" {
		return false
	}

	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}

	return true
}
