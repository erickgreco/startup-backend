package handler

import (
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/http/dto"
	"github.com/erickgreco/startup-backend/shared/response"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ! Handler nunca importa service ni repository directamente, solo conoce el tipo domain.(Service)

type LeadsHandler struct {
	service leadsmod.LeadService
}

func NewLeadsHandler(service leadsmod.LeadService) *LeadsHandler {
	return &LeadsHandler{
		service: service,
	}
}

func (h *LeadsHandler) Create(c *gin.Context) {
	var req dto.CreateLeadRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed_to_create_lead", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	leadReq := req.ToDomain()
	// TODO: por ahora el source es hardcodeado, debera cambiar
	leadReq.Source = leadsmod.Manual

	lead, err := h.service.CreateLead(c.Request.Context(), leadReq)
	if err != nil {
		respondError(c, "failed_to_create_lead", err)
		return
	}

	response.Created(c, dto.FromLeadDomain(lead))
}

func (h *LeadsHandler) GetByStatus(c *gin.Context) {
	statusQuery := c.Query("status")
	if statusQuery == "" {
		respondError(c, "failed_to_get_lead_by_status", errMissingFilterParam)
		return
	}

	status := leadsmod.Status(statusQuery)

	leads, err := h.service.GetLeadsByStatus(c.Request.Context(), status)
	if err != nil {
		respondError(c, "failed_to_get_lead_by_status", err)
		return
	}

	response.Ok(c, dto.FromLeadDomainList(leads))
}

func (h *LeadsHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed_to_get_lead_by_id", fmt.Errorf("%w: %w", errInvalidLeadID, err))
		return
	}

	lead, err := h.service.GetLeadByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, "failed_to_get_lead_by_id", err)
		return
	}

	response.Ok(c, dto.FromLeadDomain(lead))
}

func (h *LeadsHandler) UpdateStatus(c *gin.Context) {
	var req dto.UpdateLeadStatusRequest

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed_to_update_lead_status", fmt.Errorf("%w: %w", errInvalidLeadID, err))
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed_to_update_lead_status", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	status := leadsmod.Status(req.Status)

	lead, err := h.service.UpdateLeadStatus(c.Request.Context(), id, status)
	if err != nil {
		respondError(c, "failed_to_update_lead_status", err)
		return
	}

	response.Ok(c, dto.FromLeadDomain(lead))
}

func (h *LeadsHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		respondError(c, "failed_to_delete_lead", fmt.Errorf("%w: %w", errInvalidLeadID, err))
		return
	}

	if err := h.service.DeleteLead(c.Request.Context(), id); err != nil {
		respondError(c, "failed_to_delete_lead", err)
		return
	}

	response.NoContent(c)
}

func (h *LeadsHandler) GetByEmail(c *gin.Context) {
	emailQuery := c.Query("email")
	if emailQuery == "" {
		respondError(c, "failed_to_get_lead_by_email", errMissingFilterParam)
		return
	}

	leads, err := h.service.GetLeadsByEmail(c.Request.Context(), emailQuery)
	if err != nil {
		respondError(c, "failed_to_get_lead_by_email", err)
		return
	}

	response.Ok(c, dto.FromLeadDomainList(leads))
}

func (h *LeadsHandler) List(c *gin.Context) {
	switch {
	case c.Query("email") != "":
		h.GetByEmail(c)
	case c.Query("status") != "":
		h.GetByStatus(c)
	default:
		respondError(c, "failed_to_list_leads", errMissingFilterParam)
	}
}
