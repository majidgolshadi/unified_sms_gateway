package postgres

import (
	"context"
	"net"
	"unified_sms_gateway/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepo struct {
	db *pgxpool.Pool
}

func NewAuditRepo(db *pgxpool.Pool) repository.AuditRepository {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) Log(ctx context.Context, entry *repository.AuditEntry) error {
	var ip *net.IP
	if entry.IPAddress != "" {
		parsed := net.ParseIP(entry.IPAddress)
		ip = &parsed
	}
	id := uuid.New()
	_, err := r.db.Exec(ctx,
		`INSERT INTO audit_logs (id, tenant_id, actor_id, action, resource, resource_id, metadata, ip_address, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())`,
		id, entry.TenantID, entry.ActorID, entry.Action, entry.Resource,
		entry.ResourceID, entry.Metadata, ip,
	)
	return err
}
