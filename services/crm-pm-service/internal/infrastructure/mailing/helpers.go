package mailing

import (
	"context"
	"errors"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/resend/resend-go/v4"
)

func translateError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%w: %w", domain.ErrTimeout, err)
	case errors.Is(err, resend.ErrRateLimit):
		return fmt.Errorf("%w: rate limited: %w", domain.ErrMailUnavailable, err)
	}

	// * 401/403 (key o dominio mal configurado) y 422 (payload invalido) son errores internos, no del usuario
	if apiErr, ok := errors.AsType[*resend.ResendError](err); ok {
		return fmt.Errorf("%w: resend status %d %s: %w", domain.ErrMailUnavailable, apiErr.StatusCode, apiErr.Name, err)
	}

	return fmt.Errorf("%w: %w", domain.ErrMailUnavailable, err)
}

// * Texto del usuario listo para el HTML: una sola linea y escapado
func htmlText(s string) string {
	return html.EscapeString(singleLine(s))
}

func singleLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func formatDate(t time.Time, lang string) string {
	if lang == "es" {
		return fmt.Sprintf("%d de %s %d", t.Day(), monthsES[t.Month()-1], t.Year())
	}

	return t.Format("January 2, 2006")
}
