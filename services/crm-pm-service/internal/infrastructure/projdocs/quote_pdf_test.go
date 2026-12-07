package projdocs

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/shopspring/decimal"
)

func TestQuoteRenderer_RenderQuote(t *testing.T) {
	now := time.Now()
	validUntil := now.AddDate(0, 0, 30)
	website := "https://erickgreco.dev"
	business := "Greco Dev Studio"
	desc := "Desarrollo de plataforma web completa con dashboard administrativo"
	resume := "Sistema construido en Go con PostgreSQL, API REST y panel en React"
	duration := int32(90)
	funcExample := "Ejemplo de funcionalidad va aqui"

	up := &usermod.UserProfile{
		FirstName:    "Erick",
		LastName:     "Gutierrez",
		Email:        "erick@example.com",
		PhoneNumber:  "+52 55 1234 5678",
		BusinessName: &business,
		WebsiteURL:   &website,
		Language:     "en",
	}

	q := &quotesmod.Quote{
		QuoteNumber:                  "QT-2026-001",
		ClientName:                   "Carlos Lopez",
		ClientEmail:                  "carlos@example.com",
		ClientPhone:                  "+52 55 9876 5432",
		ProjectTitle:                 "Plataforma SaaS para gestión de inventarios",
		ProjectDescription:           desc,
		ProjectResume:                &resume,
		ProjectEstimatedDurationDays: duration,
		FunctionalityExample:         &funcExample,
		Items: []quotesmod.Item{
			{
				Description: "Diseno UI/UX del dashboard",
				Quantity:    decimal.NewFromInt(1),
				Unit:        "Proyecto",
				UnitPrice:   money.FromMinor(1500000),
				SubTotal:    money.FromMinor(1500000),
			},
			{
				Description: "Desarrollo backend API REST",
				Quantity:    decimal.NewFromInt(120),
				Unit:        "Horas",
				UnitPrice:   money.FromMinor(15000),
				SubTotal:    money.FromMinor(1800000),
			},
			{
				Description: "Integracion con pasarela de pagos",
				Quantity:    decimal.NewFromInt(1),
				Unit:        "Modulo",
				UnitPrice:   money.FromMinor(1200000),
				SubTotal:    money.FromMinor(1200000),
			},
		},
		PaymentMethod: quotesmod.Milestone,
		Currency:      money.MXN,
		CreatedAt:     now,
		ValidUntil:    &validUntil,
		Subtotal:      money.FromMinor(4500000),
		Total:         money.FromMinor(4500000),
	}

	pdf, err := NewQuoteRenderer().RenderQuote(q, up)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(t.TempDir(), "test_quote.pdf"), pdf, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	t.Log("PDF generado: test_quote.pdf")
}
