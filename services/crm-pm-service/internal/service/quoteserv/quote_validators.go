package quoteserv

import (
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
)

func validateRequest(req *quotesmod.Quote) error {
	switch {
	case req.ClientName == "", req.ClientEmail == "", req.ClientPhone == "":
		return domain.ErrMissingClientData
	case req.ProjectTitle == "", req.ProjectDescription == "":
		return domain.ErrMissingProjectData
	case req.ProjectEstimatedDurationDays < 1:
		return domain.ErrInvalidProjectDuration
	}

	if err := validateRequestItems(req.Items); err != nil {
		return err
	}

	return nil
}

func validateRequestItems(reqItems []quotesmod.Item) error {
	if len(reqItems) == 0 {
		return domain.ErrMissingItems
	}

	for i, item := range reqItems {
		switch {
		case !quotesmod.IsValidQuantity(item.Quantity):
			return fmt.Errorf("items[%d]: %w", i, domain.ErrInvalidQuantity)
		case !item.UnitPrice.IsPositive():
			return fmt.Errorf("items[%d]: %w", i, domain.ErrInvalidUnitPrice)
		}
	}

	return nil
}
