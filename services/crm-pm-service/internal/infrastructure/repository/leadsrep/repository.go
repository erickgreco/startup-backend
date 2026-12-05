package leadsrep

import (
	"context"
	"fmt"
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/pgerr"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	leadQueryDuration = time.Second * 5
)

type Repository struct {
	queries *sqlgen.Queries
}

func NewLeadRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		queries: sqlgen.New(pool),
	}
}

func (r *Repository) CreateLead(ctx context.Context, lead *leadsmod.Lead) (*leadsmod.Lead, error) {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	row, err := r.queries.CreateLead(ctx, leadDomainToGen(lead))
	if err != nil {
		return nil, fmt.Errorf("leads repo: create lead: %w", pgerr.Translate(err))
	}

	return genToLeadDomain(row), nil
}

func (r *Repository) GetLeadByID(ctx context.Context, id uuid.UUID) (*leadsmod.Lead, error) {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	row, err := r.queries.GetLeadByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("leads repo: get lead by id: %w", pgerr.TranslateOne(err, domain.ErrLeadNotFound))
	}

	return genToLeadDomain(row), nil
}

func (r *Repository) GetLeadsByStatus(ctx context.Context, status leadsmod.Status) ([]*leadsmod.Lead, error) {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	rows, err := r.queries.GetLeadsByStatus(ctx, string(status))
	if err != nil {
		return nil, fmt.Errorf("leads repo: get leads by status: %w", pgerr.Translate(err))
	}

	leads := make([]*leadsmod.Lead, 0, len(rows))
	for _, row := range rows {
		leads = append(leads, genToLeadDomain(row))
	}

	return leads, nil
}

func (r *Repository) GetLeadsByEmail(ctx context.Context, email string) ([]*leadsmod.Lead, error) {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	rows, err := r.queries.GetLeadsByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("leads repo: get leads by email: %w", pgerr.Translate(err))
	}

	leads := make([]*leadsmod.Lead, 0, len(rows))
	for _, row := range rows {
		leads = append(leads, genToLeadDomain(row))
	}

	return leads, nil
}

func (r *Repository) UpdateLeadStatus(ctx context.Context, id uuid.UUID, status leadsmod.Status) (*leadsmod.Lead, error) {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	row, err := r.queries.UpdateLeadStatus(ctx, string(status), id)
	if err != nil {
		return nil, fmt.Errorf("leads repo: update lead status: %w", pgerr.TranslateOne(err, domain.ErrLeadNotFound))
	}

	return genToLeadDomain(row), nil
}

func (r *Repository) DeleteLead(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, leadQueryDuration)
	defer cancel()

	affected, err := r.queries.DeleteLead(ctx, id)
	if err != nil {
		return fmt.Errorf("leads repo: delete lead: %w", pgerr.TranslateDelete(err, domain.ErrLeadHasQuotes))
	}

	if affected == 0 {
		return fmt.Errorf("leads repo: delete lead: %w", domain.ErrLeadNotFound)
	}

	return nil
}
