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

const creditCacheTTL = 10 * time.Minute

type CreditCache struct {
	client *redis.Client
}

func NewCreditCache(client *redis.Client) *CreditCache {
	return &CreditCache{client: client}
}

func (c *CreditCache) Set(ctx context.Context, snapshot *domain.CreditSnapshot) error {
	key := creditKey(snapshot.TenantID, snapshot.ProviderID)
	data, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, creditCacheTTL).Err()
}

func (c *CreditCache) Get(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (*domain.CreditSnapshot, error) {
	key := creditKey(tenantID, providerID)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, err
	}
	var snapshot domain.CreditSnapshot
	if err = json.Unmarshal(data, &snapshot); err != nil {
		return nil, err
	}
	return &snapshot, nil
}

// SetDisabled marks a provider as disabled (credit exhausted) in routing decisions.
func (c *CreditCache) SetDisabled(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) error {
	key := fmt.Sprintf("usop:credit_disabled:%s:%s", tenantID, providerID)
	return c.client.Set(ctx, key, "1", creditCacheTTL).Err()
}

func (c *CreditCache) IsDisabled(ctx context.Context, tenantID uuid.UUID, providerID domain.ProviderID) (bool, error) {
	key := fmt.Sprintf("usop:credit_disabled:%s:%s", tenantID, providerID)
	val, err := c.client.Exists(ctx, key).Result()
	return val > 0, err
}

func creditKey(tenantID uuid.UUID, providerID domain.ProviderID) string {
	return fmt.Sprintf("usop:credit:%s:%s", tenantID, providerID)
}
