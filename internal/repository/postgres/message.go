package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MessageRepo struct {
	db *pgxpool.Pool
}

func NewMessageRepo(db *pgxpool.Pool) repository.MessageRepository {
	return &MessageRepo{db: db}
}

func (r *MessageRepo) Create(ctx context.Context, m *domain.Message) error {
	var idempotencyKey *string
	if m.IdempotencyKey != "" {
		idempotencyKey = &m.IdempotencyKey
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO messages
		 (id, tenant_id, idempotency_key, to_number, from_number, body,
		  country_code, is_international, provider_id, status, metadata, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		m.ID, m.TenantID, idempotencyKey, m.To, m.From, m.Body,
		m.CountryCode, m.IsInternational, string(m.ProviderID), string(m.Status),
		m.Metadata, m.CreatedAt, m.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("message repo create: %w", err)
	}
	return nil
}

func (r *MessageRepo) GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*domain.Message, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, COALESCE(idempotency_key,''), to_number, from_number,
		        COALESCE(body,''), body_scrubbed, country_code, is_international,
		        COALESCE(provider_id,''), COALESCE(provider_msg_id,''), status,
		        attempt_count, scheduled_at, sent_at, delivered_at,
		        COALESCE(failure_reason,''), metadata, created_at, updated_at
		 FROM messages WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return scanMessage(row)
}

func (r *MessageRepo) GetByIdempotencyKey(ctx context.Context, tenantID uuid.UUID, key string) (*domain.Message, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, COALESCE(idempotency_key,''), to_number, from_number,
		        COALESCE(body,''), body_scrubbed, country_code, is_international,
		        COALESCE(provider_id,''), COALESCE(provider_msg_id,''), status,
		        attempt_count, scheduled_at, sent_at, delivered_at,
		        COALESCE(failure_reason,''), metadata, created_at, updated_at
		 FROM messages WHERE tenant_id=$1 AND idempotency_key=$2`, tenantID, key)
	return scanMessage(row)
}

func (r *MessageRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MessageStatus, providerMsgID string) error {
	var sentAt *time.Time
	if status == domain.MessageStatusDispatched {
		now := time.Now()
		sentAt = &now
	}
	var deliveredAt *time.Time
	if status == domain.MessageStatusDelivered {
		now := time.Now()
		deliveredAt = &now
	}
	_, err := r.db.Exec(ctx,
		`UPDATE messages SET status=$1, provider_msg_id=NULLIF($2,''), sent_at=COALESCE(sent_at,$3),
		 delivered_at=COALESCE(delivered_at,$4), updated_at=NOW() WHERE id=$5`,
		string(status), providerMsgID, sentAt, deliveredAt, id,
	)
	return err
}

func (r *MessageRepo) UpdateAttemptCount(ctx context.Context, id uuid.UUID, count int, failureReason string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE messages SET attempt_count=$1, failure_reason=NULLIF($2,''), updated_at=NOW() WHERE id=$3`,
		count, failureReason, id,
	)
	return err
}

func (r *MessageRepo) ListPendingPoll(ctx context.Context, olderThan time.Duration, limit int) ([]*domain.Message, error) {
	cutoff := time.Now().Add(-olderThan)
	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, COALESCE(idempotency_key,''), to_number, from_number,
		        COALESCE(body,''), body_scrubbed, country_code, is_international,
		        COALESCE(provider_id,''), COALESCE(provider_msg_id,''), status,
		        attempt_count, scheduled_at, sent_at, delivered_at,
		        COALESCE(failure_reason,''), metadata, created_at, updated_at
		 FROM messages WHERE status='dispatched' AND updated_at < $1
		 ORDER BY updated_at ASC LIMIT $2`, cutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []*domain.Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func scanMessage(row pgx.Row) (*domain.Message, error) {
	var m domain.Message
	var providerID, status string
	var meta map[string]string
	err := row.Scan(
		&m.ID, &m.TenantID, &m.IdempotencyKey, &m.To, &m.From,
		&m.Body, &m.BodyScrubbed, &m.CountryCode, &m.IsInternational,
		&providerID, &m.ProviderMsgID, &status,
		&m.AttemptCount, &m.ScheduledAt, &m.SentAt, &m.DeliveredAt,
		&m.FailureReason, &meta, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	m.ProviderID = domain.ProviderID(providerID)
	m.Status = domain.MessageStatus(status)
	m.Metadata = meta
	return &m, nil
}
