package postgres

import (
	"context"
	"errors"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreditRepo struct {
	db *pgxpool.Pool
}

func NewCreditRepo(db *pgxpool.Pool) repository.CreditRepository {
	return &CreditRepo{db: db}
}

func (r *CreditRepo) UpsertSnapshot(ctx context.Context, s *domain.CreditSnapshot) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO credit_snapshots (id, tenant_id, provider_id, balance, currency, snapshot_at)
		 VALUES ($1,$2,$3,$4,$5,$6)`,
		s.ID, s.TenantID, string(s.ProviderID), s.Balance, s.Currency, s.SnapshotAt,
	)
	return err
}

func (r *CreditRepo) GetLatestSnapshot(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error) {
	var s domain.CreditSnapshot
	var pid string
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, provider_id, balance, currency, snapshot_at
		 FROM credit_snapshots WHERE tenant_id=$1 AND provider_id=$2
		 ORDER BY snapshot_at DESC LIMIT 1`, tenantID, string(providerID)).
		Scan(&s.ID, &s.TenantID, &pid, &s.Balance, &s.Currency, &s.SnapshotAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	s.ProviderID = domain.ProviderID(pid)
	return &s, nil
}

func (r *CreditRepo) ListLatestSnapshots(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditSnapshot, error) {
	// Distinct on provider_id, ordered by most recent
	rows, err := r.db.Query(ctx,
		`SELECT DISTINCT ON (provider_id) id, tenant_id, provider_id, balance, currency, snapshot_at
		 FROM credit_snapshots WHERE tenant_id=$1
		 ORDER BY provider_id, snapshot_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []*domain.CreditSnapshot
	for rows.Next() {
		var s domain.CreditSnapshot
		var pid string
		if err = rows.Scan(&s.ID, &s.TenantID, &pid, &s.Balance, &s.Currency, &s.SnapshotAt); err != nil {
			return nil, err
		}
		s.ProviderID = domain.ProviderID(pid)
		snapshots = append(snapshots, &s)
	}
	return snapshots, rows.Err()
}

func (r *CreditRepo) UpsertThreshold(ctx context.Context, t *domain.CreditThreshold) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO credit_thresholds (id, tenant_id, provider_id, warn_at, critical_at, notify_email, notify_url, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,NOW(),NOW())
		 ON CONFLICT (tenant_id, provider_id) DO UPDATE
		 SET warn_at=EXCLUDED.warn_at, critical_at=EXCLUDED.critical_at,
		     notify_email=EXCLUDED.notify_email, notify_url=EXCLUDED.notify_url, updated_at=NOW()`,
		t.ID, t.TenantID, string(t.ProviderID), t.WarnAt, t.CriticalAt, t.NotifyEmail, t.NotifyURL,
	)
	return err
}

func (r *CreditRepo) GetThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditThreshold, error) {
	var t domain.CreditThreshold
	var pid string
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, provider_id, warn_at, critical_at, notify_email, notify_url, created_at, updated_at
		 FROM credit_thresholds WHERE tenant_id=$1 AND provider_id=$2`, tenantID, string(providerID)).
		Scan(&t.ID, &t.TenantID, &pid, &t.WarnAt, &t.CriticalAt, &t.NotifyEmail, &t.NotifyURL, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	t.ProviderID = domain.ProviderID(pid)
	return &t, nil
}

func (r *CreditRepo) DeleteThreshold(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM credit_thresholds WHERE tenant_id=$1 AND provider_id=$2`, tenantID, string(providerID))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CreditRepo) ListThresholds(ctx context.Context, tenantID uuid.UUID) ([]*domain.CreditThreshold, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, provider_id, warn_at, critical_at, notify_email, notify_url, created_at, updated_at
		 FROM credit_thresholds WHERE tenant_id=$1`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var thresholds []*domain.CreditThreshold
	for rows.Next() {
		var t domain.CreditThreshold
		var pid string
		if err = rows.Scan(&t.ID, &t.TenantID, &pid, &t.WarnAt, &t.CriticalAt, &t.NotifyEmail, &t.NotifyURL, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.ProviderID = domain.ProviderID(pid)
		thresholds = append(thresholds, &t)
	}
	return thresholds, rows.Err()
}
