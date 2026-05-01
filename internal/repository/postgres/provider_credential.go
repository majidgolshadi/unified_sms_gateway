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

type ProviderCredentialRepo struct {
	db *pgxpool.Pool
}

func NewProviderCredentialRepo(db *pgxpool.Pool) repository.ProviderCredentialRepository {
	return &ProviderCredentialRepo{db: db}
}

func (r *ProviderCredentialRepo) Upsert(ctx context.Context, cred *domain.ProviderCredential) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO provider_credentials (id, tenant_id, provider_id, encrypted_config, enabled, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,NOW(),NOW())
		 ON CONFLICT (tenant_id, provider_id) DO UPDATE
		 SET encrypted_config=EXCLUDED.encrypted_config, enabled=EXCLUDED.enabled, updated_at=NOW()`,
		cred.ID, cred.TenantID, string(cred.ProviderID), cred.EncryptedConfig, cred.Enabled,
	)
	return err
}

func (r *ProviderCredentialRepo) GetByTenantAndProvider(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderCredential, error) {
	var cred domain.ProviderCredential
	var pid string
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, provider_id, encrypted_config, enabled, created_at, updated_at
		 FROM provider_credentials WHERE tenant_id=$1 AND provider_id=$2`, tenantID, string(providerID)).
		Scan(&cred.ID, &cred.TenantID, &pid, &cred.EncryptedConfig, &cred.Enabled, &cred.CreatedAt, &cred.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	cred.ProviderID = domain.ProviderID(pid)
	return &cred, nil
}

func (r *ProviderCredentialRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*domain.ProviderCredential, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, provider_id, encrypted_config, enabled, created_at, updated_at
		 FROM provider_credentials WHERE tenant_id=$1 ORDER BY provider_id`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []*domain.ProviderCredential
	for rows.Next() {
		var cred domain.ProviderCredential
		var pid string
		if err = rows.Scan(&cred.ID, &cred.TenantID, &pid, &cred.EncryptedConfig, &cred.Enabled, &cred.CreatedAt, &cred.UpdatedAt); err != nil {
			return nil, err
		}
		cred.ProviderID = domain.ProviderID(pid)
		creds = append(creds, &cred)
	}
	return creds, rows.Err()
}

func (r *ProviderCredentialRepo) Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM provider_credentials WHERE tenant_id=$1 AND provider_id=$2`, tenantID, string(providerID))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
