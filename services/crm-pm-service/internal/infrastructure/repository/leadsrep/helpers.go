package leadsrep

import (
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
)

func leadDomainToGen(lead *leadsmod.Lead) sqlgen.CreateLeadParams {
	return sqlgen.CreateLeadParams{
		ID:           lead.ID,
		Name:         lead.Name,
		BusinessName: lead.BusinessName,
		PhoneNumber:  lead.PhoneNumber,
		Email:        lead.Email,
		Message:      lead.Message,
		DataQuality:  string(lead.DataQuality),
		QualityScore: lead.QualityScore,
		Status:       string(lead.Status),
		Source:       string(lead.Source),
	}
}

func genToLeadDomain(row sqlgen.Lead) *leadsmod.Lead {
	return &leadsmod.Lead{
		ID:           row.ID,
		Name:         row.Name,
		BusinessName: row.BusinessName,
		PhoneNumber:  row.PhoneNumber,
		Email:        row.Email,
		Message:      row.Message,
		DataQuality:  leadsmod.Quality(row.DataQuality),
		QualityScore: row.QualityScore,
		Status:       leadsmod.Status(row.Status),
		Source:       leadsmod.Source(row.Source),
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}
