package quoteserv

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/shared/idgen"
	"github.com/erickgreco/startup-backend/shared/logger"
	"github.com/erickgreco/startup-backend/shared/money"
	"github.com/google/uuid"
)

const (
	quotePrefix = "Q"
)

type QuoteService struct {
	quoteRepo domain.QuoteRepository
	leadRepo  domain.LeadRepository
}

func NewQuoteService(quoteRepo domain.QuoteRepository, leadRepo domain.LeadRepository) *QuoteService {
	return &QuoteService{
		quoteRepo: quoteRepo,
		leadRepo:  leadRepo,
	}
}

func (s *QuoteService) CreateManualQuote(ctx context.Context, req *domain.QuoteRequest) (*domain.QuotesModel, error) {
	if err := validateRequest(req); err != nil {
		return nil, fmt.Errorf("quote_service: create_manual_quote: %w", err)
	}

	quoteID := idgen.NewID()
	items, totalSubtotal, err := buildItems(quoteID, req.Items)
	if err != nil {
		return nil, fmt.Errorf("quote_service: create_manual_quote: %w", err)
	}

	quoteNumber := idgen.GenerateCode(quotePrefix, quoteID)

	quote := &domain.QuotesModel{
		ID:                           quoteID,
		LeadID:                       nil,
		QuoteNumber:                  quoteNumber,
		ClientName:                   req.ClientName,
		ClientBusiness:               req.ClientBusiness,
		ClientEmail:                  req.ClientEmail,
		ClientPhone:                  req.ClientPhone,
		ProjectTitle:                 req.ProjectTitle,
		ProjectDescription:           req.ProjectDescription,
		ProjectResume:                req.ProjectResume,
		ProjectEstimatedDurationDays: req.ProjectEstimatedDurationDays,
		Items:                        items,
		FunctionalityExample:         req.FunctionalityExample,
		PaymentMethod:                req.PaymentMethod,
		Status:                       domain.QuoteStatusDraft,
		CreatedAt:                    time.Now(),
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     req.Currency,
		Notes:                        req.Notes,
	}

	created, err := s.quoteRepo.CreateQuote(ctx, quote)
	if err != nil {
		return nil, fmt.Errorf("quote_service: create_manual_quote: %w", err)
	}

	return created, nil
}

func (s *QuoteService) CreateQuoteFromLead(ctx context.Context, leadID uuid.UUID, req *domain.QuoteRequest) (*domain.QuotesModel, error) {
	lead, err := s.leadRepo.GetLeadByID(ctx, leadID)
	if err != nil {
		return nil, fmt.Errorf("quote_service: create_quote: %w", err)
	}

	if err := validateRequest(req); err != nil {
		return nil, fmt.Errorf("quote_service: create_quote: %w", err)
	}

	// TODO: logger solo manda en terminal, se necesita poder mostrar al usuario
	if lead.DataQuality == domain.Low {
		logger.Warn("warning", "data_quality: %v", lead.DataQuality)
	}

	quoteID := idgen.NewID()
	quoteItems, totalSubtotal, err := buildItems(quoteID, req.Items)
	if err != nil {
		return nil, fmt.Errorf("quote_service: create_quote: %w", err)
	}

	quoteNumber := idgen.GenerateCode(quotePrefix, quoteID)

	quote := &domain.QuotesModel{
		ID:                           quoteID,
		LeadID:                       &leadID,
		QuoteNumber:                  quoteNumber,
		ClientName:                   req.ClientName,
		ClientBusiness:               req.ClientBusiness,
		ClientEmail:                  req.ClientEmail,
		ClientPhone:                  req.ClientPhone,
		ProjectTitle:                 req.ProjectTitle,
		ProjectDescription:           req.ProjectDescription,
		ProjectResume:                req.ProjectResume,
		ProjectEstimatedDurationDays: req.ProjectEstimatedDurationDays,
		Items:                        quoteItems,
		FunctionalityExample:         req.FunctionalityExample,
		PaymentMethod:                req.PaymentMethod,
		Status:                       domain.QuoteStatusDraft,
		CreatedAt:                    time.Now(),
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     req.Currency,
		Notes:                        req.Notes,
	}

	createdQuote, err := s.quoteRepo.CreateQuote(ctx, quote)
	if err != nil {
		return nil, fmt.Errorf("quote_service: create_quote: %w", err)
	}

	return createdQuote, nil
}

func (s *QuoteService) GetQuoteByID(ctx context.Context, id uuid.UUID) (*domain.QuotesModel, error) {
	quote, err := s.quoteRepo.GetQuoteByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("quote_service: get_quote_by_id: %w", err)
	}
	return quote, nil
}

// * Metodo de pago se valida en dto por conversion a dominio (string <-> domain)
// * Actualiza el draft, no cambia status ni fechas (solo updatedAt a nivel db)
func (s *QuoteService) UpdateQuote(ctx context.Context, quoteID uuid.UUID, req *domain.QuoteRequest) (*domain.QuotesModel, error) {
	if err := validateRequest(req); err != nil {
		return nil, fmt.Errorf("quote_service: update_quote: %w", err)
	}

	existing, err := s.quoteRepo.GetQuoteByID(ctx, quoteID)
	if err != nil {
		return nil, fmt.Errorf("quote_service: update_quote: get_existing_quote: %w", err)
	}

	if existing.Status != domain.QuoteStatusDraft {
		return nil, fmt.Errorf("quote_service: update_quote: status %q: %w", existing.Status, domain.ErrQuoteNotDraft)
	}

	items, totalSubtotal, err := buildItems(existing.ID, req.Items)
	if err != nil {
		return nil, fmt.Errorf("quote_service: update_quote: %w", err)
	}

	newQuote := &domain.QuotesModel{
		ID:                           existing.ID,
		LeadID:                       existing.LeadID,
		QuoteNumber:                  existing.QuoteNumber,
		ClientName:                   req.ClientName,
		ClientBusiness:               req.ClientBusiness,
		ClientEmail:                  req.ClientEmail,
		ClientPhone:                  req.ClientPhone,
		ProjectTitle:                 req.ProjectTitle,
		ProjectDescription:           req.ProjectDescription,
		ProjectResume:                req.ProjectResume,
		ProjectEstimatedDurationDays: req.ProjectEstimatedDurationDays,
		Items:                        items,
		FunctionalityExample:         req.FunctionalityExample,
		PaymentMethod:                req.PaymentMethod,
		Status:                       domain.QuoteStatusDraft,
		CreatedAt:                    existing.CreatedAt,
		Subtotal:                     totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Total:                        totalSubtotal, // ! Por ahora los campos son iguales, falta calcular taxes
		Currency:                     req.Currency,
		Notes:                        req.Notes,
	}

	updated, err := s.quoteRepo.UpdateQuote(ctx, newQuote)
	if err != nil {
		return nil, fmt.Errorf("quote_service: update_quote: %w", err)
	}

	return updated, nil
}

func (s *QuoteService) DeleteQuote(ctx context.Context, id uuid.UUID) error {
	quote, err := s.quoteRepo.GetQuoteByID(ctx, id)
	if err != nil {
		return fmt.Errorf("quote_service: delete_quote: %w", err)
	}

	if quote.Status != domain.QuoteStatusDraft {
		return fmt.Errorf("quote_service: delete_quote: status %q: %w", quote.Status, domain.ErrQuoteNotDraft)
	}

	if err := s.quoteRepo.DeleteQuote(ctx, id); err != nil {
		return fmt.Errorf("quote_service: delete_quote: %w", err)
	}

	return nil
}

// * Arma los items y suma sus subtotales
// * Cada subtotal ya viene redondeado a centavos, la suma siempre coincide con las lineas
func buildItems(quoteID uuid.UUID, reqItems []domain.ItemRequest) ([]domain.QuoteItem, money.Amount, error) {
	items := make([]domain.QuoteItem, len(reqItems))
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

		items[i] = domain.QuoteItem{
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
