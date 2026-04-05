package storage

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) *RedisStore {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})
	return &RedisStore{client: rdb}
}

func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *RedisStore) Close() error {
	return s.client.Close()
}

func (s *RedisStore) AddCode(ctx context.Context, length int, requiredDigit int, code string) error {
	return s.client.SAdd(ctx, keyByLengthAndDigit(length, requiredDigit), code).Err()
}

func (s *RedisStore) RemoveCode(ctx context.Context, length int, requiredDigit int, code string) error {
	return s.client.SRem(ctx, keyByLengthAndDigit(length, requiredDigit), code).Err()
}

func (s *RedisStore) IsCodeExists(ctx context.Context, length int, requiredDigit int, code string) (bool, error) {
	return s.client.SIsMember(ctx, keyByLengthAndDigit(length, requiredDigit), code).Result()
}

func (s *RedisStore) GetCodesCount(ctx context.Context, length int, requiredDigit int) (int64, error) {
	return s.client.SCard(ctx, keyByLengthAndDigit(length, requiredDigit)).Result()
}

func (s *RedisStore) ClearCodes(ctx context.Context, length int, requiredDigit int) error {
	return s.client.Del(ctx, keyByLengthAndDigit(length, requiredDigit)).Err()
}

func (s *RedisStore) SeedDigitFromLegacy(ctx context.Context, length int, requiredDigit int) error {
	if requiredDigit != 7 {
		return nil
	}

	targetKey := keyByLengthAndDigit(length, requiredDigit)
	targetCount, err := s.client.SCard(ctx, targetKey).Result()
	if err != nil {
		return err
	}
	if targetCount > 0 {
		return nil
	}

	legacyKey := legacyKeyByLength(length)
	members, err := s.client.SMembers(ctx, legacyKey).Result()
	if err != nil {
		return nil
	}

	digitStr := strconv.Itoa(requiredDigit)
	filtered := make([]interface{}, 0, len(members))
	for _, m := range members {
		if strings.Contains(m, digitStr) {
			filtered = append(filtered, m)
		}
	}
	if len(filtered) == 0 {
		return nil
	}

	return s.client.SAdd(ctx, targetKey, filtered...).Err()
}

func legacyKeyByLength(length int) string {
	return fmt.Sprintf("safe:codes:%d", length)
}

func keyByLengthAndDigit(length int, requiredDigit int) string {
	return fmt.Sprintf("safe:codes:%d:must_digit:%d", length, requiredDigit)
}
