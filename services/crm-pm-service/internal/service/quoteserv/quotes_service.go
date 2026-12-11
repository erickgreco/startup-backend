package quoteserv

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/docsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/mailmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/shared/idgen"
	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
)

const (
	quotePrefix       = "Q"
	quoteValidityDays = 30
)

type QuoteService struct {
	quoteRepo     quotesmod.QuoteRepository
	leadRepo      leadsmod.LeadRepository
	quoteRenderer docsmod.QuoteRenderer
	quoteMailer   mailmod.QuoteMailer
}

func NewQuoteService(quoteRepo quotesmod.QuoteRepository, leadRepo leadsmod.LeadRepository, quoteRenderer docsmod.QuoteRenderer, quoteMailer mailmod.QuoteMailer) *QuoteService {
	return &QuoteService{
		quoteRepo:     quoteRepo,
		leadRepo:      leadRepo,
		quoteRenderer: quoteRenderer,
		quoteMailer:   quoteMailer,
	}
}

// TODO: linter marcara error en manejo de errores, passthorugh
func (s *QuoteService) CreateManualQuote(ctx context.Context, quoteReq *quotesmod.Quote) (*quotesmod.Quote, error) {
	if err := validateRequest(quoteReq); err != nil {
		return nil, fmt.Errorf("quote service: create manual quote: %w", err)
	}

	quoteID := idgen.NewID()
	items, totalSubtotal, err := buildItems(quoteID, quoteReq.Items)
	if err != nil {
		return nil, fmt.Errorf("quote service: create manual quote: %w", err)
	}

	quoteNumber := idgen.GenerateCode(quotePrefix, quoteID)
	createdAt := time.Now()
	validUntil := createdAt.AddDate(0, 0, quoteValidityDays)

	quote := &quotesmod.Quote{
		ID:                           quoteID,
		LeadID:                       nil,
		QuoteNumber:                  quoteNumber,
		ClientName:                   quoteReq.ClientName,
		ClientBusiness:               quoteReq.ClientBusiness,
		ClientEmail:                  quoteReq.ClientEmail,
		ClientPhone:                  quoteReq.ClientPhone,
		ProjectTitle:                 quoteReq.ProjectTitle,
		ProjectDescription:           quoteReq.ProjectDescription,
		ProjectResume:                quoteReq.ProjectResume,
		ProjectEstimatedDurationDays: quoteReq.ProjectEstimatedDurationDays,
		Items:                        items,
		FunctionalityExample:         quoteReq.FunctionalityExample,
		PaymentMethod:                quoteReq.PaymentMethod,
		Status:                       quotesmod.Draft,
		CreatedAt:                    createdAt,
		ValidUntil:                   &validUntil,
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     quoteReq.Currency,
		Notes:                        quoteReq.Notes,
	}

	created, err := s.quoteRepo.CreateQuote(ctx, quote)
	if err != nil {
		return nil, fmt.Errorf("quote service: create manual quote: %w", err)
	}

	return created, nil
}

// TODO: agregar go routine para regresar lead a new en caso de rechazo o expiracion
// TODO: agregar go routine para actualizar el valid until de un quote hasta que el status sea sent
func (s *QuoteService) CreateQuoteFromLead(ctx context.Context, leadID uuid.UUID, quoteReq *quotesmod.Quote) (*quotesmod.Quote, error) {
	lead, err := s.leadRepo.GetLeadByID(ctx, leadID)
	if err != nil {
		return nil, fmt.Errorf("quote service: create quote: %w", err)
	}

	if lead.Status != leadsmod.New {
		return nil, fmt.Errorf("quote service: create quote: lead status %q: %w", lead.Status, domain.ErrLeadNotQuotable)
	}

	if err = validateRequest(quoteReq); err != nil {
		return nil, fmt.Errorf("quote service: create quote: %w", err)
	}

	quoteID := idgen.NewID()
	quoteItems, totalSubtotal, err := buildItems(quoteID, quoteReq.Items)
	if err != nil {
		return nil, fmt.Errorf("quote service: create quote: %w", err)
	}

	quoteNumber := idgen.GenerateCode(quotePrefix, quoteID)
	createdAt := time.Now()
	validUntil := createdAt.AddDate(0, 0, quoteValidityDays)

	quote := &quotesmod.Quote{
		ID:                           quoteID,
		LeadID:                       &leadID,
		QuoteNumber:                  quoteNumber,
		ClientName:                   quoteReq.ClientName,
		ClientBusiness:               quoteReq.ClientBusiness,
		ClientEmail:                  quoteReq.ClientEmail,
		ClientPhone:                  quoteReq.ClientPhone,
		ProjectTitle:                 quoteReq.ProjectTitle,
		ProjectDescription:           quoteReq.ProjectDescription,
		ProjectResume:                quoteReq.ProjectResume,
		ProjectEstimatedDurationDays: quoteReq.ProjectEstimatedDurationDays,
		Items:                        quoteItems,
		FunctionalityExample:         quoteReq.FunctionalityExample,
		PaymentMethod:                quoteReq.PaymentMethod,
		Status:                       quotesmod.Draft,
		CreatedAt:                    createdAt,
		ValidUntil:                   &validUntil,
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     quoteReq.Currency,
		Notes:                        quoteReq.Notes,
	}

	createdQuote, err := s.quoteRepo.CreateQuoteForLead(ctx, quote)
	if err != nil {
		return nil, fmt.Errorf("quote service: create quote: %w", err)
	}

	return createdQuote, nil
}

func (s *QuoteService) GetQuoteByID(ctx context.Context, id uuid.UUID) (*quotesmod.Quote, error) {
	quote, err := s.quoteRepo.GetQuoteByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("quote service: get quote by id: %w", err)
	}
	return quote, nil
}

// * Metodo de pago se valida en dto por conversion a dominio (string <-> domain)
// * Actualiza el draft, no cambia status ni fechas (solo updatedAt a nivel db)
func (s *QuoteService) UpdateQuote(ctx context.Context, quoteID uuid.UUID, quoteReq *quotesmod.Quote) (*quotesmod.Quote, error) {
	if err := validateRequest(quoteReq); err != nil {
		return nil, fmt.Errorf("quote service: update quote: %w", err)
	}

	existing, err := s.quoteRepo.GetQuoteByID(ctx, quoteID)
	if err != nil {
		return nil, fmt.Errorf("quote service: update quote: get existing quote: %w", err)
	}

	if existing.Status != quotesmod.Draft {
		return nil, fmt.Errorf("quote service: update quote: status %q: %w", existing.Status, domain.ErrQuoteNotDraft)
	}

	items, totalSubtotal, err := buildItems(existing.ID, quoteReq.Items)
	if err != nil {
		return nil, fmt.Errorf("quote service: update quote: %w", err)
	}

	newQuote := &quotesmod.Quote{
		ID:                           existing.ID,
		LeadID:                       existing.LeadID,
		QuoteNumber:                  existing.QuoteNumber,
		ClientName:                   quoteReq.ClientName,
		ClientBusiness:               quoteReq.ClientBusiness,
		ClientEmail:                  quoteReq.ClientEmail,
		ClientPhone:                  quoteReq.ClientPhone,
		ProjectTitle:                 quoteReq.ProjectTitle,
		ProjectDescription:           quoteReq.ProjectDescription,
		ProjectResume:                quoteReq.ProjectResume,
		ProjectEstimatedDurationDays: quoteReq.ProjectEstimatedDurationDays,
		Items:                        items,
		FunctionalityExample:         quoteReq.FunctionalityExample,
		PaymentMethod:                quoteReq.PaymentMethod,
		Status:                       quotesmod.Draft,
		CreatedAt:                    existing.CreatedAt,
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     quoteReq.Currency,
		Notes:                        quoteReq.Notes,
	}

	updated, err := s.quoteRepo.UpdateQuote(ctx, newQuote)
	if err != nil {
		return nil, fmt.Errorf("quote service: update quote: %w", err)
	}

	return updated, nil
}

func (s *QuoteService) DeleteQuote(ctx context.Context, id uuid.UUID) error {
	quote, err := s.quoteRepo.GetQuoteByID(ctx, id)
	if err != nil {
		return fmt.Errorf("quote service: delete quote: %w", err)
	}

	if quote.Status != quotesmod.Draft {
		return fmt.Errorf("quote service: delete quote: status %q: %w", quote.Status, domain.ErrQuoteNotDraft)
	}

	if err := s.quoteRepo.DeleteQuote(ctx, id); err != nil {
		return fmt.Errorf("quote service: delete quote: %w", err)
	}

	return nil
}

// * Arma los items y suma sus subtotales
// * Cada subtotal ya viene redondeado a centavos, la suma siempre coincide con las lineas
func buildItems(quoteID uuid.UUID, reqItems []quotesmod.Item) ([]quotesmod.Item, money.Amount, error) {
	items := make([]quotesmod.Item, len(reqItems))
	itemCreation := time.Now()

	var total money.Amount

	for i, item := range reqItems {
		subtotal, err := item.UnitPrice.Mul(item.Quantity)
		if err != nil {
			return nil, money.Amount{}, fmt.Errorf("items[%d]: %w: %w", i, domain.ErrAmountOutOfRange, err)
		}

		total, err = total.Add(subtotal)
		if err != nil {
			return nil, money.Amount{}, fmt.Errorf("items[%d]: %w: %w", i, domain.ErrAmountOutOfRange, err)
		}

		items[i] = quotesmod.Item{
			ID:          idgen.NewID(),
			QuoteID:     quoteID,
			Description: item.Description,
			Quantity:    item.Quantity,
			Unit:        item.Unit,
			UnitPrice:   item.UnitPrice,
			SubTotal:    subtotal,
			SortOrder:   i,
			CreatedAt:   itemCreation,
		}
	}

	return items, total, nil
}
