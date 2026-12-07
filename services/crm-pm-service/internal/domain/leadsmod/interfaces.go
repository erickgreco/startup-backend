package leadsmod

import (
	"context"

	"github.com/google/uuid"
)

type LeadRepository interface {
	CreateLead(ctx context.Context, lead *Lead) (*Lead, error)
	GetLeadByID(ctx context.Context, id uuid.UUID) (*Lead, error)
	GetLeadsByStatus(ctx context.Context, status Status) ([]*Lead, error)
	GetLeadsByEmail(ctx context.Context, email string) ([]*Lead, error)
	UpdateLeadStatus(ctx context.Context, id uuid.UUID, status Status) (*Lead, error)
	DeleteLead(ctx context.Context, id uuid.UUID) error
}

type LeadService interface {
	CreateLead(ctx context.Context, lead *Lead) (*Lead, error)
	GetLeadsByStatus(ctx context.Context, status Status) ([]*Lead, error)
	GetLeadByID(ctx context.Context, id uuid.UUID) (*Lead, error)
	UpdateLeadStatus(ctx context.Context, id uuid.UUID, status Status) (*Lead, error)
	DeleteLead(ctx context.Context, id uuid.UUID) error
	GetLeadsByEmail(ctx context.Context, email string) ([]*Lead, error)
}
