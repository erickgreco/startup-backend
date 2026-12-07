package pgerr

import (
	"context"
	"errors"
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// * Traduce errores de Postgres a errores de dominio, no define errores propios
// * El error original siempre se conserva para el log
func Translate(err error) error {
	if pgconn.Timeout(err) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", domain.ErrTimeout, err)
	}

	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return fmt.Errorf("%w: %w", domain.ErrInternal, err)
	}

	switch {
	case pgErr.Code == pgerrcode.QueryCanceled:
		return fmt.Errorf("%w: %w", domain.ErrTimeout, err)
	case pgErr.Code == pgerrcode.NotNullViolation:
		return fmt.Errorf("%w: column %q: %w", domain.ErrInternal, pgErr.ColumnName, err)
	case pgErr.Code == pgerrcode.UniqueViolation:
		return fmt.Errorf("%w: constraint %q: %w", domain.ErrAlreadyExists, pgErr.ConstraintName, err)
	case pgerrcode.IsIntegrityConstraintViolation(pgErr.Code):
		return fmt.Errorf("%w: constraint %q: %w", domain.ErrInvalidData, pgErr.ConstraintName, err)
	case pgerrcode.IsDataException(pgErr.Code):
		return fmt.Errorf("%w: %w", domain.ErrInvalidData, err)
	default:
		return fmt.Errorf("%w: %w", domain.ErrInternal, err)
	}
}

// * Para queries :one que buscan por id (SELECT o UPDATE -> RETURNING): sin filas es notFound
func TranslateOne(err error, notFound *domain.Error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %w", notFound, err)
	}

	return Translate(err)
}

// * Para DELETE: si otra tabla aun referencia el registro es inUse
func TranslateDelete(err error, inUse *domain.Error) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if ok && (pgErr.Code == pgerrcode.ForeignKeyViolation || pgErr.Code == pgerrcode.RestrictViolation) {
		return fmt.Errorf("%w: constraint %q: %w", inUse, pgErr.ConstraintName, err)
	}

	return Translate(err)
}
