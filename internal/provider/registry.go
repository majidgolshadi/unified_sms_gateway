package provider

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"unified_sms_gateway/internal/domain"
	"unified_sms_gateway/internal/provider/providerw"
	"unified_sms_gateway/internal/provider/providerx"
	"unified_sms_gateway/internal/provider/providery"
	"unified_sms_gateway/internal/provider/providerz"

	"github.com/google/uuid"
)

// CredentialGetter is a narrow interface so Registry only depends on the one
// method it needs, avoiding a full import of the credential service package.
type CredentialGetter interface {
	Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderConfig, error)
}

// Registry creates provider adapters on demand. Adapters are not cached because
// credentials may be updated at any time; the Redis encrypted-blob cache in
// ProviderCredentialService handles the read latency instead.
type Registry struct {
	creds      CredentialGetter
	httpClient *http.Client
	logger     *slog.Logger
}

func NewRegistry(creds CredentialGetter, httpClient *http.Client, logger *slog.Logger) *Registry {
	return &Registry{creds: creds, httpClient: httpClient, logger: logger}
}

func (r *Registry) GetAdapter(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (Adapter, error) {
	cfg, err := r.creds.Get(ctx, tenantID, providerID)
	if err != nil {
		return nil, fmt.Errorf("registry: get credentials for %s: %w", providerID, err)
	}
	return r.build(providerID, cfg)
}

// build is the explicit registration point for all provider adapters.
// Unknown providers fail here rather than silently at send time.
func (r *Registry) build(providerID domain.ProviderID, cfg *domain.ProviderConfig) (Adapter, error) {
	switch providerID {
	case domain.ProviderX:
		return providerx.New(*cfg, r.httpClient, r.logger), nil
	case domain.ProviderY:
		return providery.New(*cfg, r.httpClient, r.logger), nil
	case domain.ProviderZ:
		return providerz.New(*cfg, r.httpClient, r.logger), nil
	case domain.ProviderW:
		return providerw.New(*cfg, r.httpClient, r.logger), nil
	default:
		return nil, fmt.Errorf("registry: unknown provider %q", providerID)
	}
}
