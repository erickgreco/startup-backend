package quotesmod

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestIsValidQuantity(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "integer", input: "16", want: true},
		{name: "two decimals", input: "0.01", want: true},
		{name: "scientific notation in range", input: "1e2", want: true},
		{name: "max", input: "99999999.99", want: true},
		{name: "above max", input: "100000000", want: false},
		{name: "three decimals", input: "1.005", want: false},
		{name: "zero", input: "0", want: false},
		{name: "negative", input: "-1", want: false},
		{name: "huge exponent", input: "1e100000000", want: false},
		{name: "tiny exponent", input: "1e-100000000", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := decimal.NewFromString(tt.input)
			if err != nil {
				t.Fatalf("NewFromString_failed: %v", err)
			}

			if got := IsValidQuantity(q); got != tt.want {
				t.Errorf("Expected_valid: %v Got: %v", tt.want, got)
			}
		})
	}
}
