package redis

import "context"

type IRedisCli interface {
	HGet(ctx context.Context, key, sub string) (reply string, err error)
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	HSet(ctx context.Context, key, sub string, val interface{}) (reply int, err error)
	HMSet(ctx context.Context, key string, subKV map[string]interface{}) (string, error)
	HMGet(ctx context.Context, key string, subKeys []string) (map[string]string, error)
	EvalShaWithHash(ctx context.Context, hash string, keyCount int, keysAndArgs []interface{}) (interface{}, error)
	Eval(ctx context.Context, src string, keyCount int, keysAndArgs []interface{}) (interface{}, error)
	ZAdd(ctx context.Context, key string, score float64, member interface{}) (int, error)
	Expire(ctx context.Context, key string, ttl int64) (int, error)
	ZRange(ctx context.Context, key string, start, end int64) ([]string, error)
	MDel(ctx context.Context, keys ...string) (int, error)
	Do(ctx context.Context, cmd string, arg ...interface{}) (reply interface{}, err error)
}
