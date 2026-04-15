package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisSessionStore persists sessions in Redis.
// Key format: <prefix>:session:<id>  (JSON blob)
// Index:      <prefix>:sessions:index (ZSET, score = updated_at_ms)
type RedisSessionStore struct {
	client    *redis.Client
	keyPrefix string
	ttl       time.Duration
}

// NewRedisSessionStore creates a Redis-backed store.
func NewRedisSessionStore(addr, keyPrefix string, ttl time.Duration) *RedisSessionStore {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisSessionStore{
		client:    rdb,
		keyPrefix: keyPrefix,
		ttl:       ttl,
	}
}

func (s *RedisSessionStore) sessionKey(id string) string {
	return s.keyPrefix + ":session:" + id
}

func (s *RedisSessionStore) indexKey() string {
	return s.keyPrefix + ":sessions:index"
}

// Save stores the session as a JSON blob and updates the ZSET index.
func (s *RedisSessionStore) Save(ctx context.Context, session *Session) error {
	data, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	updatedAtMs := float64(monotonicMillis())
	pipe := s.client.Pipeline()
	pipe.Set(ctx, s.sessionKey(session.ID), data, s.ttl)
	pipe.ZAdd(ctx, s.indexKey(), redis.Z{
		Score:  updatedAtMs,
		Member: session.ID,
	})
	if s.ttl > 0 {
		pipe.Expire(ctx, s.indexKey(), s.ttl*2)
	}
	_, err = pipe.Exec(ctx)
	return err
}

// Load retrieves a session by ID.
func (s *RedisSessionStore) Load(ctx context.Context, id string) (*Session, error) {
	data, err := s.client.Get(ctx, s.sessionKey(id)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("session %q not found", id)
		}
		return nil, err
	}
	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("parse session: %w", err)
	}
	return &session, nil
}

// LoadLatest returns the most recently updated session.
func (s *RedisSessionStore) LoadLatest(ctx context.Context) (*Session, error) {
	// ZREVRANGEBYSCORE returns highest scores first
	ids, err := s.client.ZRevRange(ctx, s.indexKey(), 0, 0).Result()
	if err != nil || len(ids) == 0 {
		return nil, fmt.Errorf("no sessions found")
	}
	return s.Load(ctx, ids[0])
}

// List returns session summaries sorted by UpdatedAt descending.
func (s *RedisSessionStore) List(ctx context.Context) ([]SessionSummary, error) {
	// Get all session IDs with scores
	members, err := s.client.ZRevRangeWithScores(ctx, s.indexKey(), 0, -1).Result()
	if err != nil {
		return nil, err
	}

	summaries := make([]SessionSummary, 0, len(members))
	for _, m := range members {
		id := m.Member.(string)
		data, err := s.client.Get(ctx, s.sessionKey(id)).Bytes()
		if err != nil {
			continue // skip stale index entries
		}
		var session Session
		if err := json.Unmarshal(data, &session); err != nil {
			continue
		}
		summaries = append(summaries, SessionSummary{
			ID:        session.ID,
			Model:     session.Model,
			UpdatedAt: session.UpdatedAt,
			Messages:  len(session.Messages),
		})
	}

	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].UpdatedAt.After(summaries[j].UpdatedAt)
	})
	return summaries, nil
}

// Delete removes a session from Redis.
func (s *RedisSessionStore) Delete(ctx context.Context, id string) error {
	pipe := s.client.Pipeline()
	pipe.Del(ctx, s.sessionKey(id))
	pipe.ZRem(ctx, s.indexKey(), id)
	_, err := pipe.Exec(ctx)
	return err
}
