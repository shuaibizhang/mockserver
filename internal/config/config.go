package config

import (
	serverCfg "github.com/shuaibizhang/mockserver/internal/server/config"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store/db"
	"github.com/shuaibizhang/mockserver/internal/store/redis"

	"github.com/spf13/viper"
)

var (
	cfg *Config
)

type Config struct {
	TcpRuleEngineServer serverCfg.Config `mapstructure:"mock_tcp_rule_engine_server"`
	TcpMockLinkServer   serverCfg.Config `mapstructure:"mock_tcp_mock_link_server"`
	ServerConfig        MockConfig       `mapstructure:"server"`
	MysqlConfig         db.Config        `mapstructure:"mysql"`
	RedisConfig         redis.Config     `mapstructure:"redis"`
}

type MockConfig struct {
	HttpPort int `mapstructure:"http_port"`
	GrpcPort int `mapstructure:"grpc_port"`
}

func GetConfig() *Config {
	return cfg
}

func Init(configPath string) {
	vp := viper.New()
	vp.SetConfigFile(configPath)
	if err := vp.ReadInConfig(); err != nil {
		panic(err)
	}

	cfg = &Config{}
	// 读取所有配置，使用 Unmarshal 解析到 cfg
	// 注意：Viper Unmarshal 需要结构体字段名与配置文件 key 对应 (通过 mapstructure tag)
	// 如果配置文件是 [mock_tcp_rule_engine_server]，Viper 会将其作为一个 map 解析
	// 我们需要确保 Config 结构体能匹配这个结构

	if err := vp.Unmarshal(cfg); err != nil {
		panic(err)
	}
}
