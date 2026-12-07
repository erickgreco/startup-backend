package leadserv

import (
	"context"
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/shared/idgen"
	"github.com/google/uuid"
)

type Service struct {
	repo     leadsmod.LeadRepository
	analyzer *LocalLeadAnalyzer
}

func NewLeadService(repo leadsmod.LeadRepository) *Service {
	return &Service{
		repo:     repo,
		analyzer: NewLocalLeadAnalyzer(),
	}
}

func (s *Service) CreateLead(ctx context.Context, lead *leadsmod.Lead) (*leadsmod.Lead, error) {
	if !lead.Source.IsValid() {
		return nil, fmt.Errorf("leads service: create lead: source %q: %w", lead.Source, domain.ErrInvalidLeadSource)
	}

	if lead.Name == "" || lead.Email == "" || lead.PhoneNumber == "" {
		return nil, fmt.Errorf("leads service: create lead: %w", domain.ErrMissingRequiredFields)
	}

	analysis := s.analyzer.Analyze(lead.Message)

	model := &leadsmod.Lead{
		ID:           idgen.NewID(),
		Name:         lead.Name,
		BusinessName: lead.BusinessName,
		PhoneNumber:  lead.PhoneNumber,
		Email:        lead.Email,
		Message:      lead.Message,
		DataQuality:  analysis.QA,
		QualityScore: analysis.Score,
		Status:       leadsmod.New,
		Source:       lead.Source,
	}

	lead, err := s.repo.CreateLead(ctx, model)
	if err != nil {
		return nil, fmt.Errorf("leads service: create lead: %w", err)
	}

	return lead, nil
}

func (s *Service) GetLeadsByStatus(ctx context.Context, status leadsmod.Status) ([]*leadsmod.Lead, error) {
	leads, err := s.repo.GetLeadsByStatus(ctx, status)
	if err != nil {
		return nil, fmt.Errorf("leads service: get leads by status: %w", err)
	}

	return leads, nil
}

func (s *Service) GetLeadByID(ctx context.Context, id uuid.UUID) (*leadsmod.Lead, error) {
	lead, err := s.repo.GetLeadByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("leads service: get lead by id: %w", err)
	}

	return lead, nil
}

func (s *Service) UpdateLeadStatus(ctx context.Context, id uuid.UUID, status leadsmod.Status) (*leadsmod.Lead, error) {
	if !status.IsValid() {
		return nil, fmt.Errorf("leads service: update lead status: status: %q: %w", status, domain.ErrInvalidLeadStatus)
	}

	lead, err := s.repo.UpdateLeadStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("leads service: update lead status: %w", err)
	}

	return lead, nil
}

func (s *Service) DeleteLead(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.DeleteLead(ctx, id); err != nil {
		return fmt.Errorf("leads service: delete lead: %w", err)
	}

	return nil
}

func (s *Service) GetLeadsByEmail(ctx context.Context, email string) ([]*leadsmod.Lead, error) {
	leads, err := s.repo.GetLeadsByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("leads service: get leads by email: %w", err)
	}

	return leads, nil
}
