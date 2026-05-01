package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProviderID string

const (
	ProviderX ProviderID = "provider_x"
	ProviderY ProviderID = "provider_y"
	ProviderZ ProviderID = "provider_z"
	ProviderW ProviderID = "provider_w"
)

type ProviderStatus string

const (
	ProviderStatusHealthy   ProviderStatus = "healthy"
	ProviderStatusDegraded  ProviderStatus = "degraded"
	ProviderStatusUnhealthy ProviderStatus = "unhealthy"
)

type ProviderCredential struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	ProviderID      ProviderID
	EncryptedConfig []byte
	Enabled         bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ProviderConfig holds decrypted credentials. Never stored in plain text.
type ProviderConfig struct {
	APIKey    string            `json:"api_key"`
	APISecret string            `json:"api_secret,omitempty"`
	Endpoint  string            `json:"endpoint,omitempty"`
	SenderID  string            `json:"sender_id,omitempty"`
	Extra     map[string]string `json:"extra,omitempty"`
}

type ProviderHealthStatus struct {
	ProviderID  ProviderID
	TenantID    uuid.UUID
	Status      ProviderStatus
	Latency     time.Duration
	ErrorRate   float64
	LastChecked time.Time
	Incident    *ProviderIncident
}

func (h *ProviderHealthStatus) IsHealthy() bool {
	return h.Status == ProviderStatusHealthy
}

type ProviderIncident struct {
	StartedAt   time.Time
	Description string
}
