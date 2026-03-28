package redis

import (
	goredis "github.com/redis/go-redis/v9"
)

// Config Redis 配置
type Config struct {
	Addr     string `mapstructure:"addr"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// ToRedisOptions 转换为 go-redis 的配置
func (c *Config) ToRedisOptions() *goredis.Options {
	return &goredis.Options{
		Addr:     c.Addr,
		Password: c.Password,
		DB:       0,
	}
}
