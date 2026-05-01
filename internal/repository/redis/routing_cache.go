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

const routingCacheTTL = 5 * time.Minute

type RoutingCache struct {
	client *redis.Client
}

func NewRoutingCache(client *redis.Client) *RoutingCache {
	return &RoutingCache{client: client}
}

func (c *RoutingCache) SetPolicy(ctx context.Context, policy *domain.RoutingPolicy) error {
	key := fmt.Sprintf("usop:routing:%s", policy.TenantID)
	data, err := json.Marshal(policy)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, routingCacheTTL).Err()
}

func (c *RoutingCache) GetPolicy(ctx context.Context, tenantID uuid.UUID) (*domain.RoutingPolicy, error) {
	key := fmt.Sprintf("usop:routing:%s", tenantID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var policy domain.RoutingPolicy
	if err = json.Unmarshal(data, &policy); err != nil {
		return nil, err
	}
	return &policy, nil
}

func (c *RoutingCache) Invalidate(ctx context.Context, tenantID uuid.UUID) error {
	key := fmt.Sprintf("usop:routing:%s", tenantID)
	return c.client.Del(ctx, key).Err()
}
