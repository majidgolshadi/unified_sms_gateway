// Package provider defines the plug-in contract for SMS provider integrations.
// Adding a new provider means implementing Adapter and registering it in Registry.build —
// no other layer needs to change.
package provider

import (
	"context"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/google/uuid"
)

// Adapter is the single contract every SMS provider must satisfy.
// Keeping it narrow means the routing and orchestration layers never import
// provider-specific packages; they only see this interface.
type Adapter interface {
	ProviderID() domain.ProviderID

	// CheckHealth is called by the HealthPoller (30s interval). Latency is stored
	// so the dashboard can surface provider response times alongside up/down status.
	CheckHealth(ctx context.Context) (latency time.Duration, err error)

	SendSingle(ctx context.Context, msg *domain.Message) (providerMsgID string, err error)

	// SendBatch allows partial success — the map contains only successfully dispatched IDs.
	// Callers must compare len(result) to len(msgs) to detect failures.
	// Implementations that lack a native batch API should fan-out SendSingle internally.
	SendBatch(ctx context.Context, msgs []*domain.Message) (map[uuid.UUID]string, error)

	// GetDeliveryStatus is used by DeliveryTracker polling. The providerMsgID was stored
	// on the Message record at dispatch time.
	GetDeliveryStatus(ctx context.Context, providerMsgID string) (*domain.DeliveryStatus, error)

	// GetCreditBalance is called by CreditPoller. Each adapter reads balance for the
	// tenant-specific credentials it was built with, so credit is per-tenant-per-provider.
	GetCreditBalance(ctx context.Context) (*domain.CreditSnapshot, error)
}
