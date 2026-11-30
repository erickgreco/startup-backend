package money

import (
	"errors"
	"strings"
	"testing"
)

func TestParseCurrency(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		want    Currency
		wantErr error
	}{
		{name: "mxn", code: "MXN", want: MXN},
		{name: "usd", code: "USD", want: USD},
		{name: "lowercase", code: "mxn", want: MXN},
		{name: "unsupported iso currency should fail", code: "EUR", wantErr: ErrInvalidCurrency},
		{name: "currency without decimals should fail", code: "JPY", wantErr: ErrInvalidCurrency},
		{name: "no currency code should fail", code: "XXX", wantErr: ErrInvalidCurrency},
		{name: "testing code should fail", code: "XTS", wantErr: ErrInvalidCurrency},
		{name: "spaces should fail", code: " MXN", wantErr: ErrInvalidCurrency},
		{name: "empty should fail", code: "", wantErr: ErrInvalidCurrency},
		{name: "too long should fail", code: strings.Repeat("M", 1000), wantErr: ErrInvalidCurrency},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCurrency(tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Expected_error: %v Got: %v", tt.wantErr, err)
			}

			if got != tt.want {
				t.Errorf("Expected_currency: %v Got: %v", tt.want, got)
			}
		})
	}
}

func TestCurrency_Value(t *testing.T) {
	got, err := MXN.Value()
	if err != nil {
		t.Fatalf("Value_failed: %v", err)
	}

	if got != "MXN" {
		t.Errorf("Expected_value: MXN Got: %v", got)
	}

	if _, err := (Currency{}).Value(); !errors.Is(err, ErrInvalidCurrency) {
		t.Errorf("Expected_error: %v Got: %v", ErrInvalidCurrency, err)
	}
}

func TestCurrency_Scan(t *testing.T) {
	tests := []struct {
		name    string
		src     any
		want    Currency
		wantErr bool
	}{
		{name: "supported currency", src: "USD", want: USD},
		{name: "unsupported currency should fail", src: "EUR", wantErr: true},
		{name: "null should fail", src: nil, wantErr: true},
		{name: "int should fail", src: int64(1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Currency

			err := c.Scan(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Expected_error: %v Got: %v", tt.wantErr, err)
			}

			if c != tt.want {
				t.Errorf("Expected_currency: %v Got: %v", tt.want, c)
			}
		})
	}
}
