package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/shared/logger"
	"github.com/erickgreco/startup-backend/shared/response"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	logger.Init("error")
	gin.SetMode(gin.TestMode)

	os.Exit(m.Run())
}

func TestRespondError(t *testing.T) {
	// * Nunca debe aparecer en la respuesta
	const secret = "secret_detail"

	wrap := func(err error) error {
		return fmt.Errorf("quote_service: %w: %w", err, errors.New(secret))
	}

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid", err: wrap(domain.ErrInvalidUnitPrice), wantStatus: http.StatusBadRequest, wantCode: "invalid_unit_price"},
		{name: "not found", err: wrap(domain.ErrQuoteNotFound), wantStatus: http.StatusNotFound, wantCode: "quote_not_found"},
		{name: "conflict", err: wrap(domain.ErrQuoteNotDraft), wantStatus: http.StatusConflict, wantCode: "quote_not_draft"},
		{name: "timeout", err: wrap(domain.ErrTimeout), wantStatus: http.StatusGatewayTimeout, wantCode: "operation_timed_out"},
		{name: "internal", err: wrap(domain.ErrInternal), wantStatus: http.StatusInternalServerError, wantCode: "internal_error"},
		{name: "http request error", err: wrap(errInvalidReqBody), wantStatus: http.StatusBadRequest, wantCode: "invalid_request_body"},
		{name: "not a domain error", err: errors.New(secret), wantStatus: http.StatusInternalServerError, wantCode: "internal_error"},
		{
			name:       "internal kind hides its code",
			err:        &domain.Error{Kind: domain.KindInternal, Code: secret},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
		{
			name:       "unknown kind",
			err:        &domain.Error{Kind: domain.Kind(99), Code: secret},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
		{
			name:       "joined errors use the first one",
			err:        errors.Join(domain.ErrInvalidName, domain.ErrInvalidLastName),
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)

			respondError(c, "test", tt.err)

			if w.Code != tt.wantStatus {
				t.Errorf("Expected_status: %v Got: %v", tt.wantStatus, w.Code)
			}

			var body response.Response
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("Unmarshal_failed: %v", err)
			}

			if body.Error == nil || body.Error.Code != tt.wantCode || body.Error.Message == "" {
				t.Errorf("Expected_code: %v Got: %+v", tt.wantCode, body.Error)
			}

			if strings.Contains(w.Body.String(), secret) || strings.Contains(w.Body.String(), "quote_service") {
				t.Errorf("Expected_no_internal_details Got: %s", w.Body.String())
			}
		})
	}
}

func TestRespondError_ClientClosedRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)

	respondError(c, "test", fmt.Errorf("%w: %w", domain.ErrInternal, context.Canceled))
	c.Writer.WriteHeaderNow()

	if w.Code != statusClientClosedRequest {
		t.Errorf("Expected_status: %v Got: %v", statusClientClosedRequest, w.Code)
	}

	if w.Body.Len() != 0 {
		t.Errorf("Expected_empty_body Got: %s", w.Body.String())
	}
}
