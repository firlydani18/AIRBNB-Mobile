package idempotency

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/redis/go-redis/v9"
)

var ErrInProgress = errors.New("idempotency key is currently in progress")

type Guard interface {
	Run(ctx context.Context, key string, fn func() error) error
	Close() error
}

type guard struct {
	cfg      config.Config
	redis    *redis.Client
	useRedis bool

	mu      sync.Mutex
	doneMem map[string]time.Time
	lockMem map[string]time.Time
}

func NewGuard(cfg config.Config) Guard {
	g := &guard{
		cfg:      cfg,
		useRedis: false,
		doneMem:  make(map[string]time.Time),
		lockMem:  make(map[string]time.Time),
	}
	if cfg.RedisURL != "" {
		if opts, err := redis.ParseURL(cfg.RedisURL); err == nil {
			g.redis = redis.NewClient(opts)
			g.useRedis = true
		}
	}
	return g
}

func (g *guard) Run(ctx context.Context, key string, fn func() error) error {
	if key == "" {
		return fn()
	}
	if g.useRedis {
		return g.runRedis(ctx, key, fn)
	}
	return g.runMemory(key, fn)
}

func (g *guard) runRedis(ctx context.Context, key string, fn func() error) error {
	doneKey := "idem:done:" + key
	lockKey := "idem:lock:" + key

	exists, err := g.redis.Exists(ctx, doneKey).Result()
	if err == nil && exists > 0 {
		return nil
	}

	lockTTL := 2 * time.Minute
	ok, err := g.redis.SetNX(ctx, lockKey, "1", lockTTL).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrInProgress
	}
	defer g.redis.Del(ctx, lockKey)

	if err := fn(); err != nil {
		return err
	}
	doneTTL := time.Duration(g.cfg.IdempotencyTTLHrs) * time.Hour
	return g.redis.Set(ctx, doneKey, "1", doneTTL).Err()
}

func (g *guard) runMemory(key string, fn func() error) error {
	now := time.Now()
	doneUntil := now.Add(time.Duration(g.cfg.IdempotencyTTLHrs) * time.Hour)
	lockUntil := now.Add(2 * time.Minute)

	g.mu.Lock()
	if expiry, ok := g.doneMem[key]; ok && expiry.After(now) {
		g.mu.Unlock()
		return nil
	}
	if expiry, ok := g.lockMem[key]; ok && expiry.After(now) {
		g.mu.Unlock()
		return ErrInProgress
	}
	g.lockMem[key] = lockUntil
	g.mu.Unlock()

	err := fn()

	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.lockMem, key)
	if err != nil {
		return err
	}
	g.doneMem[key] = doneUntil
	return nil
}

func (g *guard) Close() error {
	if g.redis == nil {
		return nil
	}
	if err := g.redis.Close(); err != nil {
		return fmt.Errorf("close redis guard: %w", err)
	}
	return nil
}
