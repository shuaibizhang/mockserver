package proto

import (
	"bufio"
	"context"
	"github.com/shuaibizhang/mockserver/internal/server/message"
)

type Protocol interface {
	// Hit 探测协议，如果匹配返回 nil，否则返回 error
	Hit(ctx context.Context, reader *bufio.Reader) error

	// Pack 封包，将消息对象序列化为字节流
	Pack(ctx context.Context, msg message.IMessage) ([]byte, error)

	// Unpack 解包，从 reader 中读取数据并解析为消息对象
	Unpack(ctx context.Context, reader *bufio.Reader, maxMsgLen uint32) (message.IMessage, error)

	// IsKeepAlive 判断是否保持连接
	IsKeepAlive(ctx context.Context) bool
}
