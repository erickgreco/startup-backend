package money

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func mustDecimal(t *testing.T, s string) decimal.Decimal {
	t.Helper()

	d, err := decimal.NewFromString(s)
	if err != nil {
		t.Fatalf("NewFromString_failed: %v", err)
	}

	return d
}

// * Revisa el resultado de una operacion que devuelve (Amount, error)
func assertAmount(t *testing.T, got Amount, err error, wantMinor int64, wantErr error) {
	t.Helper()

	if !errors.Is(err, wantErr) {
		t.Fatalf("Expected_error: %v Got: %v", wantErr, err)
	}

	if got.Minor() != wantMinor {
		t.Errorf("Expected_minor: %v Got: %v", wantMinor, got.Minor())
	}
}

func TestParseAmount(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr error
	}{
		{name: "integer", input: "10", want: 1000},
		{name: "one decimal", input: "10.5", want: 1050},
		{name: "two decimals", input: "10.05", want: 1005},
		{name: "zero", input: "0", want: 0},
		{name: "negative zero", input: "-0.00", want: 0},
		{name: "less than one", input: "0.01", want: 1},
		{name: "negative", input: "-10.50", want: -1050},
		{name: "negative less than one", input: "-0.50", want: -50},
		{name: "leading zeros", input: "0010.50", want: 1050},
		{name: "max allowed", input: "999999999.99", want: 99999999999},
		{name: "min allowed", input: "-999999999.99", want: -99999999999},

		{name: "above max should fail", input: "1000000000.00", wantErr: ErrOutOfRange},
		{name: "below min should fail", input: "-1000000000.00", wantErr: ErrOutOfRange},
		{name: "int64 wrap around should fail", input: "184467440737095517.16", wantErr: ErrOutOfRange},
		{name: "above int64 should fail", input: "9999999999999999999999", wantErr: ErrOutOfRange},

		{name: "three decimals should fail", input: "10.001", wantErr: ErrTooManyDecimals},
		{name: "three decimals ending in zero should fail", input: "10.500", wantErr: ErrTooManyDecimals},

		{name: "empty should fail", input: "", wantErr: ErrInvalidFormat},
		{name: "only sign should fail", input: "-", wantErr: ErrInvalidFormat},
		{name: "only point should fail", input: ".", wantErr: ErrInvalidFormat},
		{name: "missing integer part should fail", input: ".50", wantErr: ErrInvalidFormat},
		{name: "missing decimal part should fail", input: "10.", wantErr: ErrInvalidFormat},
		{name: "two points should fail", input: "1.2.3", wantErr: ErrInvalidFormat},
		{name: "double sign should fail", input: "--1", wantErr: ErrInvalidFormat},
		{name: "sign in decimals should fail", input: "1.-5", wantErr: ErrInvalidFormat},
		{name: "plus sign should fail", input: "+10", wantErr: ErrInvalidFormat},
		{name: "spaces should fail", input: " 10 ", wantErr: ErrInvalidFormat},
		{name: "thousands separator should fail", input: "1,000.00", wantErr: ErrInvalidFormat},
		{name: "underscore should fail", input: "1_000", wantErr: ErrInvalidFormat},
		{name: "letters should fail", input: "abc", wantErr: ErrInvalidFormat},
		{name: "non ascii digits should fail", input: "١٠", wantErr: ErrInvalidFormat},
		{name: "scientific notation should fail", input: "1e3", wantErr: ErrInvalidFormat},
		{name: "huge exponent should fail", input: "1e100000000", wantErr: ErrInvalidFormat},
		{name: "input too long should fail", input: strings.Repeat("9", 1000), wantErr: ErrInvalidFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAmount(tt.input)

			assertAmount(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestAmount_String(t *testing.T) {
	tests := []struct {
		name  string
		minor int64
		want  string
	}{
		{name: "zero", minor: 0, want: "0.00"},
		{name: "one cent", minor: 1, want: "0.01"},
		{name: "positive", minor: 123456, want: "1234.56"},
		{name: "negative less than one", minor: -50, want: "-0.50"},
		{name: "negative", minor: -123456, want: "-1234.56"},
		{name: "max int64", minor: math.MaxInt64, want: "92233720368547758.07"},
		{name: "min int64", minor: math.MinInt64, want: "-92233720368547758.08"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromMinor(tt.minor).String(); got != tt.want {
				t.Errorf("Expected_string: %v Got: %v", tt.want, got)
			}
		})
	}
}

func TestAmount_Add(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int64
		want    int64
		wantErr error
	}{
		{name: "positives", a: 100, b: 250, want: 350},
		{name: "negative", a: 100, b: -250, want: -150},
		{name: "zero", a: 100, b: 0, want: 100},
		{name: "exact max", a: math.MaxInt64 - 1, b: 1, want: math.MaxInt64},
		{name: "exact min", a: math.MinInt64 + 1, b: -1, want: math.MinInt64},
		{name: "opposite extremes", a: math.MaxInt64, b: math.MinInt64, want: -1},
		{name: "overflow should fail", a: math.MaxInt64, b: 1, wantErr: ErrOutOfRange},
		{name: "underflow should fail", a: math.MinInt64, b: -1, wantErr: ErrOutOfRange},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FromMinor(tt.a).Add(FromMinor(tt.b))

			assertAmount(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestAmount_Mul(t *testing.T) {
	d := decimal.RequireFromString

	tests := []struct {
		name    string
		minor   int64
		factor  decimal.Decimal
		want    int64
		wantErr error
	}{
		{name: "integer factor", minor: 50000, factor: d("40"), want: 2000000},
		{name: "rounds down", minor: 1001, factor: d("0.33"), want: 330},
		{name: "rounds up", minor: 1005, factor: d("0.33"), want: 332},
		{name: "half rounds away from zero", minor: 1, factor: d("0.5"), want: 1},
		{name: "negative half rounds away from zero", minor: -1, factor: d("0.5"), want: -1},
		{name: "negative factor", minor: 1000, factor: d("-1.5"), want: -1500},
		{name: "positive exponent", minor: 5, factor: d("1e2"), want: 500},
		{name: "zero factor", minor: 1000, factor: d("0"), want: 0},
		{name: "zero amount", minor: 0, factor: d("5"), want: 0},
		// * decimal >= v1.5 rechaza exponentes > 10000 en NewFromString
		{name: "zero with huge exponent", minor: 1000, factor: decimal.New(0, 100_000_000), want: 0},
		{name: "zero amount with huge factor", minor: 0, factor: decimal.New(1, 100_000_000), want: 0},
		{name: "exact max", minor: math.MaxInt64, factor: d("1"), want: math.MaxInt64},
		{name: "max factor decimals", minor: 100, factor: d("0.000000000000000001"), want: 0},

		{name: "overflow should fail", minor: math.MaxInt64, factor: d("2"), wantErr: ErrOutOfRange},
		{name: "underflow should fail", minor: math.MinInt64, factor: d("2"), wantErr: ErrOutOfRange},
		{name: "huge factor should fail", minor: 1, factor: decimal.New(1, 100_000_000), wantErr: ErrOutOfRange},
		{name: "huge negative factor should fail", minor: 1, factor: decimal.New(-1, 100_000_000), wantErr: ErrOutOfRange},
		{name: "tiny factor should fail", minor: 1, factor: decimal.New(1, -100_000_000), wantErr: ErrTooManyDecimals},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()

			got, err := FromMinor(tt.minor).Mul(tt.factor)

			assertAmount(t, got, err, tt.want, tt.wantErr)

			// * Sin los limites del factor, los exponentes enormes tardan minutos
			if elapsed := time.Since(start); elapsed > time.Second {
				t.Errorf("Expected_under: 1s Got: %v", elapsed)
			}
		})
	}
}

// * Dos lineas de 0.33 x 10.05 = 3.32 + 3.32, el total debe ser 6.64 y no 6.63
func TestAmount_LinesMatchTotal(t *testing.T) {
	price, err := ParseAmount("10.05")
	if err != nil {
		t.Fatalf("ParseAmount_failed: %v", err)
	}

	var total Amount
	for range 2 {
		line, err := price.Mul(mustDecimal(t, "0.33"))
		if err != nil {
			t.Fatalf("Mul_failed: %v", err)
		}

		if total, err = total.Add(line); err != nil {
			t.Fatalf("Add_failed: %v", err)
		}
	}

	if total.String() != "6.64" {
		t.Errorf("Expected_total: 6.64 Got: %v", total)
	}
}

func TestAmount_Predicates(t *testing.T) {
	tests := []struct {
		name         string
		minor        int64
		wantZero     bool
		wantPositive bool
	}{
		{name: "zero", minor: 0, wantZero: true},
		{name: "positive", minor: 1, wantPositive: true},
		{name: "negative", minor: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := FromMinor(tt.minor)

			if a.IsZero() != tt.wantZero {
				t.Errorf("Expected_is_zero: %v Got: %v", tt.wantZero, a.IsZero())
			}
			if a.IsPositive() != tt.wantPositive {
				t.Errorf("Expected_is_positive: %v Got: %v", tt.wantPositive, a.IsPositive())
			}
		})
	}
}

func TestAmount_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    int64
		wantErr bool
	}{
		{name: "int64", src: int64(1050), want: 1050},
		{name: "above parse limit", src: int64(math.MaxInt64), want: math.MaxInt64},
		{name: "null should fail", src: nil, wantErr: true},
		{name: "string should fail", src: "1050", wantErr: true},
		{name: "float should fail", src: 10.50, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a Amount

			err := a.Scan(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Expected_error: %v Got: %v", tt.wantErr, err)
			}

			if a.Minor() != tt.want {
				t.Errorf("Expected_minor: %v Got: %v", tt.want, a.Minor())
			}
		})
	}
}

func TestAmount_Value(t *testing.T) {
	got, err := FromMinor(1050).Value()
	if err != nil {
		t.Fatalf("Value_failed: %v", err)
	}

	if got != int64(1050) {
		t.Errorf("Expected_value: 1050 Got: %v", got)
	}
}

// * Todo lo que ParseAmount acepta debe sobrevivir String -> ParseAmount
func FuzzParseAmount(f *testing.F) {
	for _, seed := range []string{"0", "10.5", "-0.01", "999999999.99", "1e9", "10.001", ""} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, s string) {
		a, err := ParseAmount(s)
		if err != nil {
			return
		}

		again, err := ParseAmount(a.String())
		if err != nil {
			t.Fatalf("Reparse_failed: %q -> %q: %v", s, a, err)
		}

		if again != a {
			t.Errorf("Expected_amount: %v Got: %v", a, again)
		}
	})
}
