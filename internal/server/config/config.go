package server

type Config struct {
	Name             string `mapstructure:"name" toml:"name" json:"name"`                                              // 服务器名称
	IPVersion        string `mapstructure:"ip_version" toml:"ip_version" json:"ip_version"`                            // 服务器IP版本
	IP               string `mapstructure:"ip" toml:"ip" json:"ip"`                                                    // 服务器IP
	Port             int    `mapstructure:"port" toml:"port" json:"port"`                                              // 服务器端口
	MaxConn          int    `mapstructure:"max_conn" toml:"max_conn" json:"max_conn"`                                  // 最大连接数
	MaxMsgLen        uint32 `mapstructure:"max_msg_len" toml:"max_msg_len" json:"max_msg_len"`                         // 最大消息长度
	WorkerPoolSize   uint32 `mapstructure:"worker_pool_size" toml:"worker_pool_size" json:"worker_pool_size"`          // 工作池数量
	MaxWorkerTaskLen uint32 `mapstructure:"max_worker_task_len" toml:"max_worker_task_len" json:"max_worker_task_len"` // 每个工作池最大任务数
}
