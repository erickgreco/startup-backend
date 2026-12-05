package leadsmod

import (
	"time"

	"github.com/google/uuid"
)

type Lead struct {
	ID           uuid.UUID
	Name         string
	BusinessName string
	PhoneNumber  string
	Email        string
	Message      string
	DataQuality  Quality
	QualityScore float64 // 0-100
	Status       Status
	Source       Source
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
