package pgerr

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

func TestTranslate(t *testing.T) {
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
			got := Translate(tt.err)

			if !errors.Is(got, tt.wantErr) {
				t.Errorf("Expected error: %v | Got: %v", tt.wantErr, got)
			}

			if !errors.Is(got, tt.err) {
				t.Errorf("Expected cause: %v | Got: %v", tt.err, got)
			}
		})
	}
}

func TestTranslateOne(t *testing.T) {
	if got := TranslateOne(pgx.ErrNoRows, domain.ErrLeadNotFound); !errors.Is(got, domain.ErrLeadNotFound) {
		t.Errorf("Expected error: %v | Got: %v", domain.ErrLeadNotFound, got)
	}

	if got := TranslateOne(context.DeadlineExceeded, domain.ErrLeadNotFound); !errors.Is(got, domain.ErrTimeout) {
		t.Errorf("Expected error: %v | Got: %v", domain.ErrTimeout, got)
	}
}
