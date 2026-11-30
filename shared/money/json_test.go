package money

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

// * Los campos van por valor y por puntero, como en un DTO o en un log
type jsonPayload struct {
	Amount   Amount    `json:"amount"`
	Currency Currency  `json:"currency"`
	Tax      *Amount   `json:"tax"`
	Other    *Currency `json:"other"`
}

func TestJSON_RoundTrip(t *testing.T) {
	const want = `{"amount":"-0.50","currency":"MXN","tax":null,"other":null}`

	payload := jsonPayload{Amount: FromMinor(-50), Currency: MXN}

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Marshal_failed: %v", err)
	}

	if string(data) != want {
		t.Fatalf("Expected_json: %s Got: %s", want, data)
	}

	var got jsonPayload
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal_failed: %v", err)
	}

	if got != payload {
		t.Errorf("Expected_payload: %v Got: %v", payload, got)
	}
}

func TestAmount_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		minor int64
		want  string
	}{
		{name: "zero", minor: 0, want: `"0.00"`},
		{name: "positive", minor: 1050, want: `"10.50"`},
		{name: "beyond float64 precision", minor: math.MaxInt64, want: `"92233720368547758.07"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(FromMinor(tt.minor))
			if err != nil {
				t.Fatalf("Marshal_failed: %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("Expected_json: %s Got: %s", tt.want, got)
			}
		})
	}
}

func TestAmount_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr error
	}{
		{name: "string", input: `"10.50"`, want: 1050},
		{name: "three decimals should fail", input: `"10.001"`, wantErr: ErrTooManyDecimals},
		{name: "above max should fail", input: `"1000000000.00"`, wantErr: ErrOutOfRange},
		{name: "huge exponent should fail", input: `"1e100000000"`, wantErr: ErrInvalidFormat},
		{name: "number should fail", input: `10.50`, wantErr: ErrInvalidFormat},
		{name: "null should fail", input: `null`, wantErr: ErrInvalidFormat},
		{name: "object should fail", input: `{}`, wantErr: ErrInvalidFormat},
		{name: "empty string should fail", input: `""`, wantErr: ErrInvalidFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Amount
			err := json.Unmarshal([]byte(tt.input), &got)

			assertAmount(t, got, err, tt.want, tt.wantErr)
		})
	}
}

func TestCurrency_MarshalJSON_Empty(t *testing.T) {
	if _, err := json.Marshal(Currency{}); !errors.Is(err, ErrInvalidCurrency) {
		t.Errorf("Expected_error: %v Got: %v", ErrInvalidCurrency, err)
	}
}

func TestCurrency_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Currency
		wantErr error
	}{
		{name: "supported currency", input: `"USD"`, want: USD},
		{name: "lowercase", input: `"mxn"`, want: MXN},
		{name: "unsupported currency should fail", input: `"EUR"`, wantErr: ErrInvalidCurrency},
		{name: "number should fail", input: `1`, wantErr: ErrInvalidCurrency},
		{name: "null should fail", input: `null`, wantErr: ErrInvalidCurrency},
		{name: "object should fail", input: `{}`, wantErr: ErrInvalidCurrency},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Currency

			err := json.Unmarshal([]byte(tt.input), &got)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Expected_error: %v Got: %v", tt.wantErr, err)
			}

			if got != tt.want {
				t.Errorf("Expected_currency: %v Got: %v", tt.want, got)
			}
		})
	}
}
