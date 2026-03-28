package proto

import "sort"

// 定义一个全局的map，以插件的形式注册服务器支持的协议

var (
	// supportedProtocolsMap 存储所有注册的协议
	// Key: 协议名称, Value: 协议实例
	supportedProtocolsMap = make(map[string]Protocol)
)

// RegisterProtocol 注册协议
// name: 协议名称 (如 "http", "zinx", "thrift")
// protocol: 协议实例
func RegisterProtocol(name string, protocol Protocol) {
	supportedProtocolsMap[name] = protocol
}

// GetProtocols 获取所有注册的协议列表
// 返回的协议列表通常用于 Hit 探测
// 顺序可能重要，如果需要特定顺序，可以后续改进
// 目前返回 map 的所有 value
func GetProtocols() []Protocol {
	protocols := make([]Protocol, 0, len(supportedProtocolsMap))

	// 为了保持确定的顺序（例如测试或优先级），我们可以先排序 keys
	keys := make([]string, 0, len(supportedProtocolsMap))
	for k := range supportedProtocolsMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		protocols = append(protocols, supportedProtocolsMap[k])
	}
	return protocols
}
