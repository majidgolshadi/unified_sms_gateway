package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unified_sms_gateway/internal/domain"

	"github.com/redis/go-redis/v9"
)

const tenantCacheTTL = 10 * time.Minute

type TenantCache struct {
	client *redis.Client
}

func NewTenantCache(client *redis.Client) *TenantCache {
	return &TenantCache{client: client}
}

func (c *TenantCache) Set(ctx context.Context, tenant *domain.Tenant) error {
	key := fmt.Sprintf("usop:tenant:%s", tenant.ID)
	data, err := json.Marshal(tenant)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, tenantCacheTTL).Err()
}

func (c *TenantCache) Get(ctx context.Context, tenantID string) (*domain.Tenant, error) {
	key := fmt.Sprintf("usop:tenant:%s", tenantID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var t domain.Tenant
	if err = json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return &t, nil
}

func (c *TenantCache) Invalidate(ctx context.Context, tenantID string) error {
	return c.client.Del(ctx, fmt.Sprintf("usop:tenant:%s", tenantID)).Err()
}
