package dto

import (
	"time"

	"github.com/erickgreco/startup-backend/services/crm-pm-service/internal/domain/leadsmod"
	"github.com/google/uuid"
)

type CreateLeadRequest struct {
	Name         string `json:"name" binding:"required"`
	BusinessName string `json:"business_name" binding:"required"`
	PhoneNumber  string `json:"phone_number" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Message      string `json:"message" binding:"required"`
}

func (r CreateLeadRequest) ToDomain() *leadsmod.Lead {
	return &leadsmod.Lead{
		Name:         r.Name,
		BusinessName: r.BusinessName,
		PhoneNumber:  r.PhoneNumber,
		Email:        r.Email,
		Message:      r.Message,
		// ** Los llena el service o la db
		ID:           uuid.Nil,
		DataQuality:  "",
		QualityScore: 0,
		Status:       "",
		CreatedAt:    time.Time{},
		UpdatedAt:    time.Time{},
		// ** Lo asigna el handler segun el endpoint
		Source: "",
	}
}

type UpdateLeadStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=new quoted converted lost merged"`
}
