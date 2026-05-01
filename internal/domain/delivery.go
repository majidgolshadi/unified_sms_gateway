package domain

import (
	"time"

	"github.com/google/uuid"
)

type DeliveryStatus struct {
	MessageID     uuid.UUID
	TenantID      uuid.UUID
	ProviderID    ProviderID
	ProviderMsgID string
	Status        MessageStatus
	RawStatus     string
	ErrorCode     string
	ErrorMessage  string
	UpdatedAt     time.Time
}

type DeliveryEvent struct {
	ID         uuid.UUID
	MessageID  uuid.UUID
	TenantID   uuid.UUID
	EventType  string
	ProviderID ProviderID
	RawPayload []byte
	OccurredAt time.Time
	CreatedAt  time.Time
}
