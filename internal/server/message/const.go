package message

// MsgID 定义消息 ID 枚举
const (
	// MsgID_HTTP 代表 HTTP 协议通道
	MsgID_HTTP uint32 = 0
	// MsgID_ZINX 代表 Zinx 二进制协议通道 (预留)
	MsgID_ZINX uint32 = 1
	// MsgID_THRIFT 代表 Thrift 二进制协议通道 (预留)
	MsgID_THRIFT uint32 = 2
	// MsgID_HEARTBEAT 代表心跳包 (预留)
	MsgID_HEARTBEAT uint32 = 100
	// MsgID_ANY 代表匹配任意协议通道 (兜底路由)
	MsgID_ANY uint32 = 0xFFFFFFFF
)
