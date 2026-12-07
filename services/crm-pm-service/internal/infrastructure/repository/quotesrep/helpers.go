package quotesrep

import (
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/repository/sqlgen"
)

func quoteDomainToGen(quote *quotesmod.Quote) sqlgen.CreateQuoteParams {
	return sqlgen.CreateQuoteParams{
		ID:                           quote.ID,
		LeadID:                       quote.LeadID,
		QuoteNumber:                  quote.QuoteNumber,
		ClientName:                   quote.ClientName,
		ClientBusiness:               quote.ClientBusiness,
		ClientEmail:                  quote.ClientEmail,
		ClientPhone:                  quote.ClientPhone,
		ProjectTitle:                 quote.ProjectTitle,
		ProjectDescription:           quote.ProjectDescription,
		ProjectResume:                quote.ProjectResume,
		ProjectEstimatedDurationDays: quote.ProjectEstimatedDurationDays,
		FunctionalityExample:         quote.FunctionalityExample,
		PaymentMethod:                string(quote.PaymentMethod),
		Status:                       string(quote.Status),
		CreatedAt:                    quote.CreatedAt,
		ValidUntil:                   quote.ValidUntil,
		Subtotal:                     quote.Subtotal,
		Total:                        quote.Total,
		Currency:                     quote.Currency,
		Notes:                        quote.Notes,
	}
}

func quoteItemsDomainToGen(items []quotesmod.Item) []sqlgen.CreateQuoteItemsParams {
	params := make([]sqlgen.CreateQuoteItemsParams, 0, len(items))
	for i, item := range items {
		params = append(params, sqlgen.CreateQuoteItemsParams{
			ID:          item.ID,
			QuoteID:     item.QuoteID,
			Description: item.Description,
			Quantity:    item.Quantity,
			Unit:        item.Unit,
			UnitPrice:   item.UnitPrice,
			Subtotal:    item.SubTotal,
			SortOrder:   int32(i),
			CreatedAt:   item.CreatedAt,
		})
	}

	return params
}

func genToQuoteDomain(row sqlgen.Quote, items []sqlgen.QuoteItem) *quotesmod.Quote {
	return &quotesmod.Quote{
		ID:                           row.ID,
		LeadID:                       row.LeadID,
		QuoteNumber:                  row.QuoteNumber,
		ClientName:                   row.ClientName,
		ClientBusiness:               row.ClientBusiness,
		ClientEmail:                  row.ClientEmail,
		ClientPhone:                  row.ClientPhone,
		ProjectTitle:                 row.ProjectTitle,
		ProjectDescription:           row.ProjectDescription,
		ProjectResume:                row.ProjectResume,
		ProjectEstimatedDurationDays: row.ProjectEstimatedDurationDays,
		FunctionalityExample:         row.FunctionalityExample,
		Items:                        genItemsToDomain(items),
		PaymentMethod:                quotesmod.PayMethod(row.PaymentMethod),
		Status:                       quotesmod.Status(row.Status),
		CreatedAt:                    row.CreatedAt,
		ValidUntil:                   row.ValidUntil,
		SentAt:                       row.SentAt,
		AcceptedAt:                   row.AcceptedAt,
		RejectedAt:                   row.RejectedAt,
		Subtotal:                     row.Subtotal,
		Total:                        row.Total,
		Currency:                     row.Currency,
		Notes:                        row.Notes,
		UpdatedAt:                    row.UpdatedAt,
	}
}

func genItemsToDomain(rows []sqlgen.QuoteItem) []quotesmod.Item {
	items := make([]quotesmod.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, quotesmod.Item{
			ID:          row.ID,
			QuoteID:     row.QuoteID,
			Description: row.Description,
			Quantity:    row.Quantity,
			Unit:        row.Unit,
			UnitPrice:   row.UnitPrice,
			SubTotal:    row.Subtotal,
			SortOrder:   int(row.SortOrder),
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
		})
	}

	return items
}

func quoteDomainToGenUpdate(quote *quotesmod.Quote) sqlgen.UpdateQuoteParams {
	return sqlgen.UpdateQuoteParams{
		ClientName:                   quote.ClientName,
		ClientBusiness:               quote.ClientBusiness,
		ClientEmail:                  quote.ClientEmail,
		ClientPhone:                  quote.ClientPhone,
		ProjectTitle:                 quote.ProjectTitle,
		ProjectDescription:           quote.ProjectDescription,
		ProjectResume:                quote.ProjectResume,
		ProjectEstimatedDurationDays: quote.ProjectEstimatedDurationDays,
		FunctionalityExample:         quote.FunctionalityExample,
		PaymentMethod:                string(quote.PaymentMethod),
		Subtotal:                     quote.Subtotal,
		Total:                        quote.Total,
		Currency:                     quote.Currency,
		Notes:                        quote.Notes,
		ID:                           quote.ID,
	}
}
