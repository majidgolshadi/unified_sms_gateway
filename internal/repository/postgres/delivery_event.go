package postgres

import (
	"context"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeliveryEventRepo struct {
	db *pgxpool.Pool
}

func NewDeliveryEventRepo(db *pgxpool.Pool) repository.DeliveryEventRepository {
	return &DeliveryEventRepo{db: db}
}

func (r *DeliveryEventRepo) Create(ctx context.Context, e *domain.DeliveryEvent) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO delivery_events (id, message_id, tenant_id, event_type, provider_id, raw_payload, occurred_at, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,NOW())`,
		e.ID, e.MessageID, e.TenantID, e.EventType, string(e.ProviderID), e.RawPayload, e.OccurredAt,
	)
	return err
}

func (r *DeliveryEventRepo) ListByMessage(ctx context.Context, messageID uuid.UUID) ([]*domain.DeliveryEvent, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, message_id, tenant_id, event_type, COALESCE(provider_id,''), raw_payload, occurred_at, created_at
		 FROM delivery_events WHERE message_id=$1 ORDER BY occurred_at ASC`, messageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*domain.DeliveryEvent
	for rows.Next() {
		var e domain.DeliveryEvent
		var pid string
		if err = rows.Scan(&e.ID, &e.MessageID, &e.TenantID, &e.EventType, &pid, &e.RawPayload, &e.OccurredAt, &e.CreatedAt); err != nil {
			return nil, err
		}
		e.ProviderID = domain.ProviderID(pid)
		events = append(events, &e)
	}
	return events, rows.Err()
}
