package redis

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type redisCli struct {
	client *goredis.Client
}

var (
	globalRedisCli IRedisCli
	once           sync.Once
)

// 初始化reids客户端
func Init(redisConfig *Config) {
	once.Do(func() {
		rdb := goredis.NewClient(redisConfig.ToRedisOptions())

		globalRedisCli = &redisCli{
			client: rdb,
		}
	})
}

// 获取redis客户端
func GetRedisCli(redisConfig *Config) IRedisCli {
	if globalRedisCli == nil {
		Init(redisConfig)
	}
	return globalRedisCli
}

func (r *redisCli) HGet(ctx context.Context, key, sub string) (string, error) {
	return r.client.HGet(ctx, key, sub).Result()
}

func (r *redisCli) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return r.client.HGetAll(ctx, key).Result()
}

func (r *redisCli) HSet(ctx context.Context, key, sub string, val interface{}) (int, error) {
	// HSet in go-redis returns number of fields added
	n, err := r.client.HSet(ctx, key, sub, val).Result()
	return int(n), err
}

func (r *redisCli) HMSet(ctx context.Context, key string, subKV map[string]interface{}) (string, error) {
	// HMSet is deprecated in Redis 4.0.0, use HSet with multiple fields
	// But HSet returns Int (number of fields created), while HMSet returns String ("OK")
	// If the interface expects "OK" string, we might need to simulate it or check usage.
	// go-redis HMSet returns *BoolCmd (success or not).
	// However, the interface demands (string, error).
	// Let's use HSet which accepts map[string]interface{}
	err := r.client.HSet(ctx, key, subKV).Err()
	if err != nil {
		return "", err
	}
	return "OK", nil
}

func (r *redisCli) HMGet(ctx context.Context, key string, subKeys []string) (map[string]string, error) {
	// HMGet returns []interface{}. The interface expects map[string]string.
	// We need to zip subKeys with the result.
	vals, err := r.client.HMGet(ctx, key, subKeys...).Result()
	if err != nil {
		return nil, err
	}

	if len(vals) != len(subKeys) {
		return nil, fmt.Errorf("HMGet returned %d values, expected %d", len(vals), len(subKeys))
	}

	result := make(map[string]string)
	for i, val := range vals {
		if val == nil {
			// Key doesn't exist, we can skip or set empty string.
			// Usually in Go maps if key doesn't exist it returns zero value.
			// But HMGet behavior is specific.
			// Let's skip nil values or handle them?
			// The return type is map[string]string, implying only present values or string representation.
			continue
		}
		// Assuming values are strings or convertible to strings
		strVal, ok := val.(string)
		if !ok {
			strVal = fmt.Sprintf("%v", val)
		}
		result[subKeys[i]] = strVal
	}
	return result, nil
}

func (r *redisCli) EvalShaWithHash(ctx context.Context, hash string, keyCount int, keysAndArgs []interface{}) (interface{}, error) {
	keys, args, err := splitKeysAndArgs(keyCount, keysAndArgs)
	if err != nil {
		return nil, err
	}
	return r.client.EvalSha(ctx, hash, keys, args...).Result()
}

func (r *redisCli) Eval(ctx context.Context, src string, keyCount int, keysAndArgs []interface{}) (interface{}, error) {
	keys, args, err := splitKeysAndArgs(keyCount, keysAndArgs)
	if err != nil {
		return nil, err
	}
	return r.client.Eval(ctx, src, keys, args...).Result()
}

func (r *redisCli) ZAdd(ctx context.Context, key string, score float64, member interface{}) (int, error) {
	n, err := r.client.ZAdd(ctx, key, goredis.Z{
		Score:  score,
		Member: member,
	}).Result()
	return int(n), err
}

func (r *redisCli) Expire(ctx context.Context, key string, ttl int64) (int, error) {
	// Expire returns bool. Interface returns int (1 if set, 0 if not).
	b, err := r.client.Expire(ctx, key, time.Duration(ttl)*time.Second).Result()
	if b {
		return 1, err
	}
	return 0, err
}

func (r *redisCli) ZRange(ctx context.Context, key string, start, end int64) ([]string, error) {
	return r.client.ZRange(ctx, key, start, end).Result()
}

func (r *redisCli) MDel(ctx context.Context, keys ...string) (int, error) {
	n, err := r.client.Del(ctx, keys...).Result()
	return int(n), err
}

func (r *redisCli) Do(ctx context.Context, cmd string, arg ...interface{}) (interface{}, error) {
	args := make([]interface{}, 0, len(arg)+1)
	args = append(args, cmd)
	args = append(args, arg...)
	return r.client.Do(ctx, args...).Result()
}

// Helper to split keysAndArgs based on keyCount
func splitKeysAndArgs(keyCount int, keysAndArgs []interface{}) ([]string, []interface{}, error) {
	if keyCount < 0 || keyCount > len(keysAndArgs) {
		return nil, nil, errors.New("invalid keyCount")
	}

	keys := make([]string, keyCount)
	for i := 0; i < keyCount; i++ {
		s, ok := keysAndArgs[i].(string)
		if !ok {
			return nil, nil, fmt.Errorf("key at index %d is not a string", i)
		}
		keys[i] = s
	}

	args := keysAndArgs[keyCount:]
	return keys, args, nil
}
