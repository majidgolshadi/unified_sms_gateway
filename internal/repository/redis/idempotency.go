package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// 24h matches common idempotency window expectations. Clients retrying within
// this window get the original response; after it, the key is treated as new.
const idempotencyTTL = 24 * time.Hour

type IdempotencyCache struct {
	client *redis.Client
}

func NewIdempotencyCache(client *redis.Client) *IdempotencyCache {
	return &IdempotencyCache{client: client}
}

// SetResponse stores the serialized response for an idempotency key.
// Uses SET NX (only set if not exists) to ensure first-write wins.
// Returns true if the key was newly set, false if it already existed.
func (c *IdempotencyCache) SetResponse(ctx context.Context, tenantID uuid.UUID, key string, response []byte) (bool, error) {
	redisKey := idempotencyKey(tenantID, key)
	result, err := c.client.SetNX(ctx, redisKey, response, idempotencyTTL).Result()
	return result, err
}

// GetResponse returns the cached response, or nil if not found.
func (c *IdempotencyCache) GetResponse(ctx context.Context, tenantID uuid.UUID, key string) ([]byte, error) {
	data, err := c.client.Get(ctx, idempotencyKey(tenantID, key)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	return data, nil
}

// idempotencyKey scopes the Redis key by tenantID to prevent cross-tenant collisions
// when different tenants happen to use the same idempotency string.
func idempotencyKey(tenantID uuid.UUID, key string) string {
	return fmt.Sprintf("usop:idem:%s:%s", tenantID, key)
}
