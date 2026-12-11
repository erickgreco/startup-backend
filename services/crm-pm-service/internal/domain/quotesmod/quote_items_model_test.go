package quotesmod

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestIsValidQuantity(t *testing.T) {
	d := decimal.RequireFromString

	tests := []struct {
		name  string
		input decimal.Decimal
		want  bool
	}{
		{name: "integer", input: d("16"), want: true},
		{name: "two decimals", input: d("0.01"), want: true},
		{name: "scientific notation in range", input: d("1e2"), want: true},
		{name: "max", input: d("99999999.99"), want: true},
		{name: "above max", input: d("100000000"), want: false},
		{name: "three decimals", input: d("1.005"), want: false},
		{name: "zero", input: d("0"), want: false},
		{name: "negative", input: d("-1"), want: false},
		// * decimal >= v1.5 rechaza exponentes > 10000 en NewFromString
		{name: "huge exponent", input: decimal.New(1, 100_000_000), want: false},
		{name: "tiny exponent", input: decimal.New(1, -100_000_000), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidQuantity(tt.input); got != tt.want {
				t.Errorf("Expected valid: %v Got: %v", tt.want, got)
			}
		})
	}
}
