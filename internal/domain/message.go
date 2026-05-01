package domain

import (
	"time"

	"github.com/google/uuid"
)

type MessageStatus string

const (
	MessageStatusPending    MessageStatus = "pending"
	MessageStatusQueued     MessageStatus = "queued"
	MessageStatusDispatched MessageStatus = "dispatched"
	MessageStatusDelivered  MessageStatus = "delivered"
	MessageStatusFailed     MessageStatus = "failed"
	MessageStatusExpired    MessageStatus = "expired"
)

type BatchStatus string

const (
	BatchStatusProcessing BatchStatus = "processing"
	BatchStatusComplete   BatchStatus = "complete"
	BatchStatusPartial    BatchStatus = "partial"
)

type Message struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	IdempotencyKey  string
	To              string
	From            string
	Body            string
	BodyScrubbed    bool
	CountryCode     string
	IsInternational bool
	ProviderID      ProviderID
	ProviderMsgID   string
	Status          MessageStatus
	AttemptCount    int
	ScheduledAt     *time.Time
	SentAt          *time.Time
	DeliveredAt     *time.Time
	FailureReason   string
	Metadata        map[string]string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type MessageBatch struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	IdempotencyKey string
	Messages       []*Message
	Status         BatchStatus
	TotalCount     int
	SuccessCount   int
	FailureCount   int
	CreatedAt      time.Time
}
