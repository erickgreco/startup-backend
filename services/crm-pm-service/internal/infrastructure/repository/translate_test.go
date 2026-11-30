package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestTranslateError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr *domain.Error
	}{
		{name: "context deadline", err: fmt.Errorf("pgx: %w", context.DeadlineExceeded), wantErr: domain.ErrTimeout},
		{name: "statement timeout", err: &pgconn.PgError{Code: pgerrcode.QueryCanceled}, wantErr: domain.ErrTimeout},
		{name: "unique violation", err: &pgconn.PgError{Code: pgerrcode.UniqueViolation}, wantErr: domain.ErrAlreadyExists},
		{name: "check violation", err: &pgconn.PgError{Code: pgerrcode.CheckViolation}, wantErr: domain.ErrInvalidData},
		{name: "foreign key violation", err: &pgconn.PgError{Code: pgerrcode.ForeignKeyViolation}, wantErr: domain.ErrInvalidData},
		{name: "value too long", err: &pgconn.PgError{Code: pgerrcode.StringDataRightTruncationDataException}, wantErr: domain.ErrInvalidData},
		{name: "unknown postgres error", err: &pgconn.PgError{Code: pgerrcode.UndefinedTable}, wantErr: domain.ErrInternal},
		{name: "connection error", err: errors.New("connection refused"), wantErr: domain.ErrInternal},
		{name: "unexpected no rows", err: pgx.ErrNoRows, wantErr: domain.ErrInternal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := translateError(tt.err)

			if !errors.Is(got, tt.wantErr) {
				t.Errorf("Expected_error: %v Got: %v", tt.wantErr, got)
			}

			// * La causa original debe llegar al log
			if !errors.Is(got, tt.err) {
				t.Errorf("Expected_cause: %v Got: %v", tt.err, got)
			}
		})
	}
}

func TestTranslateLookupError(t *testing.T) {
	if got := translateLookupError(pgx.ErrNoRows, domain.ErrQuoteNotFound); !errors.Is(got, domain.ErrQuoteNotFound) {
		t.Errorf("Expected_error: %v Got: %v", domain.ErrQuoteNotFound, got)
	}

	if got := translateLookupError(context.DeadlineExceeded, domain.ErrQuoteNotFound); !errors.Is(got, domain.ErrTimeout) {
		t.Errorf("Expected_error: %v Got: %v", domain.ErrTimeout, got)
	}
}
