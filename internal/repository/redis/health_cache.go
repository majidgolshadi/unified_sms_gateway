package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const healthCacheTTL = 2 * time.Minute

type HealthCache struct {
	client *redis.Client
}

func NewHealthCache(client *redis.Client) *HealthCache {
	return &HealthCache{client: client}
}

func (c *HealthCache) Set(ctx context.Context, status *domain.ProviderHealthStatus) error {
	key := healthKey(status.TenantID, status.ProviderID)
	data, err := json.Marshal(status)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, healthCacheTTL).Err()
}

func (c *HealthCache) Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.ProviderHealthStatus, error) {
	key := healthKey(tenantID, providerID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var status domain.ProviderHealthStatus
	if err = json.Unmarshal(data, &status); err != nil {
		return nil, err
	}
	return &status, nil
}

func (c *HealthCache) Delete(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	return c.client.Del(ctx, healthKey(tenantID, providerID)).Err()
}

func healthKey(tenantID uuid.UUID, providerID domain.ProviderID) string {
	return fmt.Sprintf("usop:health:%s:%s", tenantID, providerID)
}
