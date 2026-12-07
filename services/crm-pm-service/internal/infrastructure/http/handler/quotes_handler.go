package handler

import (
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/quotesmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/http/dto"
	"github.com/erickgreco/startup-backend/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ! Handler nunca importa service ni repository directamente, solo conoce el tipo domain.(Service)

type QuotesHandler struct {
	service quotesmod.QuoteService
}

func NewQuotesHandler(service quotesmod.QuoteService) *QuotesHandler {
	return &QuotesHandler{
		service: service,
	}
}

func (h *QuotesHandler) ManualCreate(c *gin.Context) {
	var req dto.CreateQuoteRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed to create quote", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	quoteReq, err := req.ToDomain()
	if err != nil {
		respondError(c, "failed to create quote", err)
		return
	}

	created, err := h.service.CreateManualQuote(c.Request.Context(), quoteReq)
	if err != nil {
		respondError(c, "failed to create quote", err)
		return
	}

	response.Created(c, dto.FromQuoteDomain(created))
}

func (h *QuotesHandler) CreateFromLead(c *gin.Context) {
	var req dto.CreateQuoteRequest

	idParam := c.Param("leadID")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed to create quote", fmt.Errorf("%w: %w", errInvalidLeadID, err))
		return
	}

	if err = c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed to create quote", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	quoteReq, err := req.ToDomain()
	if err != nil {
		respondError(c, "failed to create quote", err)
		return
	}

	quote, err := h.service.CreateQuoteFromLead(c.Request.Context(), id, quoteReq)
	if err != nil {
		respondError(c, "failed to create quote", err)
		return
	}

	response.Created(c, dto.FromQuoteDomain(quote))
}

func (h *QuotesHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed to get quote by id", fmt.Errorf("%w: %w", errInvalidQuoteID, err))
		return
	}

	quote, err := h.service.GetQuoteByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, "failed to get quote by id", err)
		return
	}

	response.Ok(c, dto.FromQuoteDomain(quote))
}

func (h *QuotesHandler) UpdateDraft(c *gin.Context) {
	var req dto.CreateQuoteRequest

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed to update quote", fmt.Errorf("%w: %w", errInvalidQuoteID, err))
		return
	}

	if err = c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed to update quote", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	quoteReq, err := req.ToDomain()
	if err != nil {
		respondError(c, "failed to update quote", err)
		return
	}

	updated, err := h.service.UpdateQuote(c.Request.Context(), id, quoteReq)
	if err != nil {
		respondError(c, "failed to update quote", err)
		return
	}

	response.Ok(c, dto.FromQuoteDomain(updated))
}

func (h *QuotesHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed to delete quote", fmt.Errorf("%w: %w", errInvalidQuoteID, err))
		return
	}

	if err := h.service.DeleteQuote(c.Request.Context(), id); err != nil {
		respondError(c, "failed to delete quote", err)
		return
	}

	response.NoContent(c)
}
