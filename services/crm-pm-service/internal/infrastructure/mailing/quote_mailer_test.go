package mailing

import (
	"os"
	"testing"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/mailmod"
	"github.com/erickgreco/startup-backend/shared/money"
)

func TestQuoteMailer_SendQuote_Resend(t *testing.T) {
	apiKey := os.Getenv("RESEND_API_KEY")
	if testing.Short() || apiKey == "" {
		t.Skip("requires RESEND_API_KEY")
	}

	m := NewQuoteMailer(apiKey)

	err := m.SendQuote(t.Context(), mailmod.QuoteEmailData{
		To:             "delivered@resend.dev",
		ClientName:     "Erick",
		ReplyTo:        "test@test.com",
		SenderName:     "Erick Gutierrez Dev",
		QuoteNumber:    "Q-TEST01",
		ProjectTitle:   `E-commerce <b>prueba</b> & "comillas"`,
		PublicURL:      "https://mainhelm.app/q/test",
		Total:          money.FromMinor(2_500_000),
		Currency:       money.MXN,
		ValidUntil:     time.Now().AddDate(0, 0, 30),
		PDF:            []byte("%PDF-1.4 test"),
		Lang:           "es",
		IdempotencyKey: "test-" + time.Now().Format(time.RFC3339Nano),
	})

	if err != nil {
		t.Fatalf("SendQuote: %v", err)
	}
}

func TestBuildQuoteMsg_EscapesUserText(t *testing.T) {
	msg := buildQuoteMsg(mailmod.QuoteEmailData{
		SenderName:   "Pérez & Asociados",
		ProjectTitle: "App <beta>",
		Lang:         "es",
	})

	if got := msg.variables["PROJECT_TITLE"]; got != "App &lt;beta&gt;" {
		t.Errorf("PROJECT_TITLE: %q", got)
	}
	if want := "Pérez & Asociados te envió una cotización: App <beta>"; msg.subject != want {
		t.Errorf("subject: %q", msg.subject)
	}
}

func TestBuildQuoteMsg_Lang(t *testing.T) {
	tests := []struct {
		lang         string
		wantTemplate string
		wantSubject  string
	}{
		{"es", "quote-send-es", "Juan te envió una cotización: App"},
		{"en", "quote-send-en", "Juan sent you a quote: App"},
		{"fr", "quote-send-es", "Juan te envió una cotización: App"},
	}

	for _, tt := range tests {
		t.Run(tt.lang, func(t *testing.T) {
			msg := buildQuoteMsg(mailmod.QuoteEmailData{
				SenderName:   "Juan",
				ProjectTitle: "App",
				Lang:         tt.lang,
			})

			if msg.templateID != tt.wantTemplate {
				t.Errorf("template: %q", msg.templateID)
			}
			if msg.subject != tt.wantSubject {
				t.Errorf("subject: %q", msg.subject)
			}
		})
	}
}
