package domain

import (
	"time"

	"github.com/google/uuid"
)

type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "active"
	TenantStatusSuspended TenantStatus = "suspended"
	TenantStatusDeleted   TenantStatus = "deleted"
)

type Tenant struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	Status    TenantStatus
	Plan      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type APIKey struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	KeyHash    string
	KeyPrefix  string
	Label      string
	Scopes     []string
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

func (k *APIKey) IsActive() bool {
	if k.RevokedAt != nil {
		return false
	}
	if k.ExpiresAt != nil && time.Now().After(*k.ExpiresAt) {
		return false
	}
	return true
}
