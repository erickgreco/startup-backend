package repository

import (
	"errors"
	"testing"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/google/uuid"
)

func TestDeleteLead(t *testing.T) {
	quoteRepo, ctx := newTestRepo(t)
	leadRepo := NewLeadRepository(testPool)

	withQuotes := seedLead(t, ctx)
	quote := newTestQuote(t)
	quote.LeadID = &withQuotes
	if _, err := quoteRepo.CreateQuote(ctx, quote); err != nil {
		t.Fatalf("CreateQuote_failed: %v", err)
	}

	tests := []struct {
		name    string
		id      uuid.UUID
		wantErr error
	}{
		{name: "lead without quotes", id: seedLead(t, ctx)},
		{name: "lead with quotes should fail", id: withQuotes, wantErr: domain.ErrLeadHasQuotes},
		{name: "unknown lead should fail", id: uuid.New(), wantErr: domain.ErrLeadNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := leadRepo.DeleteLead(ctx, tt.id); !errors.Is(err, tt.wantErr) {
				t.Errorf("Expected_error: %v Got: %v", tt.wantErr, err)
			}
		})
	}
}
