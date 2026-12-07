package handler

import (
	"fmt"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/usermod"
	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/infrastructure/http/dto"
	"github.com/erickgreco/startup-backend/shared/response"
	"github.com/gin-gonic/gin"
)

type UserProfileHandler struct {
	service usermod.UserProfileService
}

func NewUserProfileHandler(service usermod.UserProfileService) *UserProfileHandler {
	return &UserProfileHandler{
		service: service,
	}
}

func (h *UserProfileHandler) Create(c *gin.Context) {
	var req dto.UserProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, "failed to create user profile", fmt.Errorf("%w: %w", errInvalidReqBody, err))
		return
	}

	upReq, err := req.ToDomain()
	if err != nil {
		respondError(c, "failed to create user profile", err)
		return
	}

	created, err := h.service.CreateUserProfile(c.Request.Context(), upReq)
	if err != nil {
		respondError(c, "failed to create user profile", err)
		return
	}

	response.Created(c, dto.FromUserProfileDomain(created))
}
