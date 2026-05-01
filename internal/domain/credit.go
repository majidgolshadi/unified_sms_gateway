package domain

import (
	"time"

	"github.com/google/uuid"
)

type CreditSnapshot struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	ProviderID ProviderID
	Balance    float64
	Currency   string
	SnapshotAt time.Time
}

type CreditThreshold struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	ProviderID   ProviderID
	WarnAt       float64
	CriticalAt   float64
	NotifyEmail  string
	NotifyURL    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
