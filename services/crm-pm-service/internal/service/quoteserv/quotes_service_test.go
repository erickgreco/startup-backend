package quoteserv

import (
	"errors"
	"testing"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/shared/idgen"
	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/shopspring/decimal"
)

func TestBuildItems(t *testing.T) {
	const maxPrice = 99_999_999_999

	tests := []struct {
		name          string
		items         []quotesmod.Item
		wantSubtotals []int64
		wantTotal     int64
		wantErr       error
	}{
		{
			name: "integer quantities",
			items: []quotesmod.Item{
				{Quantity: decimal.NewFromInt(40), UnitPrice: money.FromMinor(50000)},
				{Quantity: decimal.NewFromInt(10), UnitPrice: money.FromMinor(5000)},
			},
			wantSubtotals: []int64{2000000, 50000},
			wantTotal:     2050000,
		},
		{
			// * 0.33 x 10.05 = 3.3165, el total debe sumar las lineas ya redondeadas
			name: "total matches rounded lines",
			items: []quotesmod.Item{
				{Quantity: decimal.New(33, -2), UnitPrice: money.FromMinor(1005)},
				{Quantity: decimal.New(33, -2), UnitPrice: money.FromMinor(1005)},
			},
			wantSubtotals: []int64{332, 332},
			wantTotal:     664,
		},
		{
			name: "line overflow should fail",
			items: []quotesmod.Item{
				{Quantity: decimal.New(1, 10), UnitPrice: money.FromMinor(maxPrice)},
			},
			wantErr: money.ErrOutOfRange,
		},
		{
			name: "total overflow should fail",
			items: []quotesmod.Item{
				{Quantity: decimal.NewFromInt(90_000_000), UnitPrice: money.FromMinor(maxPrice)},
				{Quantity: decimal.NewFromInt(90_000_000), UnitPrice: money.FromMinor(maxPrice)},
			},
			wantErr: money.ErrOutOfRange,
		},
		{
			name: "huge quantity exponent should fail",
			items: []quotesmod.Item{
				{Quantity: decimal.New(1, 100_000_000), UnitPrice: money.FromMinor(1)},
			},
			wantErr: money.ErrOutOfRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quoteID := idgen.NewID()

			items, total, err := buildItems(quoteID, tt.items)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || !errors.Is(err, domain.ErrAmountOutOfRange) {
					t.Fatalf("Expected_errors: %v, %v Got: %v", domain.ErrAmountOutOfRange, tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("Expected_no_error Got: %v", err)
			}

			if total.Minor() != tt.wantTotal {
				t.Errorf("Expected_total: %v Got: %v", tt.wantTotal, total.Minor())
			}

			for i, item := range items {
				if item.SubTotal.Minor() != tt.wantSubtotals[i] {
					t.Errorf("Expected_subtotal: %v Got: %v", tt.wantSubtotals[i], item.SubTotal.Minor())
				}
				if item.QuoteID != quoteID {
					t.Errorf("Expected_quote_id: %v Got: %v", quoteID, item.QuoteID)
				}
				if item.SortOrder != i {
					t.Errorf("Expected_sort_order: %v Got: %v", i, item.SortOrder)
				}
			}
		})
	}
}
