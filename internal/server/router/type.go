package router

import (
	"net"

	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// IConnection 定义连接接口 (Local Interface)
type IConnection interface {
	Start()
	Stop()
	GetTCPConnection() *net.TCPConn
	GetConnID() uint32
	RemoteAddr() net.Addr
	SendMessage(msgID uint32, data []byte) error
	SendResponse(msg message.IMessage) error
}

// HandlerFunc 定义处理函数类型 (Local Interface)
type HandlerFunc func(c IContext)
