package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	bizerr "employmanagement/ems/internal/pkg/errors"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Info struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
}

type Store struct {
	client *redis.Client
	prefix string
	ttl    time.Duration
}

func NewStore(client *redis.Client, ttlSeconds int) *Store {
	return &Store{
		client: client,
		prefix: "ems:session:",
		ttl:    time.Duration(ttlSeconds) * time.Second,
	}
}

func (s *Store) Create(ctx context.Context, info Info) (string, error) {
	token := uuid.NewString()
	data, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	key := s.prefix + token
	if err := s.client.Set(ctx, key, data, s.ttl).Err(); err != nil {
		return "", bizerr.New(bizerr.CodeCacheError, "cache连接失败")
	}
	return token, nil
}

func (s *Store) Get(ctx context.Context, token string) (*Info, error) {
	key := s.prefix + token
	data, err := s.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, bizerr.New(bizerr.CodeForbidden, "未登录或会话已过期")
	}
	if err != nil {
		return nil, bizerr.New(bizerr.CodeCacheError, "cache连接失败")
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("session decode: %w", err)
	}
	return &info, nil
}

func (s *Store) Delete(ctx context.Context, token string) error {
	return s.client.Del(ctx, s.prefix+token).Err()
}
