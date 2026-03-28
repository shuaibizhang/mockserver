package context

import (
	"bufio"
	"context"
	"net"

	"github.com/shuaibizhang/mockserver/internal/server/conn"
	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// ConnInfo 连接信息
type ConnInfo struct {
	ConnID     uint32
	Conn       net.Conn
	BufR       *bufio.Reader
	BufW       *bufio.Writer
	RemoteAddr net.Addr
}

type Context struct {
	// 已经和客户端建立好的连接
	conn conn.IConnection
	// 客户端请求的数据
	reqMsg message.IMessage
	// 响应数据
	respMsg message.IMessage

	// Keys for storage (like Gin)
	Keys map[string]any

	// Standard Context for cancellation/timeout
	Ctx context.Context
}

func NewContext(conn conn.IConnection, reqMsg message.IMessage) *Context {
	return &Context{
		conn:   conn,
		reqMsg: reqMsg,
		Keys:   make(map[string]any),
		Ctx:    context.Background(),
	}
}

func (c *Context) GetConnection() conn.IConnection {
	return c.conn
}

func (c *Context) GetMsgID() uint32 {
	return c.reqMsg.GetMsgID()
}

func (c *Context) GetMessage() message.IMessage {
	return c.reqMsg
}

func (c *Context) SetResponse(msg message.IMessage) {
	c.respMsg = msg
}

func (c *Context) GetResponse() message.IMessage {
	return c.respMsg
}

func (c *Context) Set(key string, value any) {
	if c.Keys == nil {
		c.Keys = make(map[string]any)
	}
	c.Keys[key] = value
}

func (c *Context) Get(key string) (value any, exists bool) {
	if c.Keys == nil {
		return nil, false
	}
	value, exists = c.Keys[key]
	return
}
