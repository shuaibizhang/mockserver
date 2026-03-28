package router

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// IContext 定义上下文接口 (Local Interface)
type IContext interface {
	// 请求信息
	GetConnection() IConnection
	GetMsgID() uint32
	// 请求消息
	GetRequest() message.IMessage

	// 响应信息
	SetResponse(msg message.IMessage)
	GetResponse() message.IMessage

	// 辅助方法，设置上下文的值，便于在中间件中传递数据
	Set(key string, value any)
	Get(key string) (value any, exists bool)

	// 中间件控制
	Next()
	Abort()
	IsAborted() bool
}

type Context struct {
	// 已经和客户端建立好的连接
	conn IConnection
	// 客户端请求的数据
	reqMsg message.IMessage
	// 客户端响应数据
	respMsg message.IMessage

	// Keys for storage (like Gin)
	Keys map[string]any

	// 标准库的context
	Ctx context.Context

	// 中间件
	Handlers []HandlerFunc
	Index    int8
}

func NewContext(conn IConnection, reqMsg message.IMessage, handlers []HandlerFunc) *Context {
	return &Context{
		conn:     conn,
		reqMsg:   reqMsg,
		Keys:     make(map[string]any),
		Ctx:      context.Background(),
		Handlers: handlers,
		Index:    -1,
	}
}

func (c *Context) Next() {
	c.Index++
	for c.Index < int8(len(c.Handlers)) {
		c.Handlers[c.Index](c)
		c.Index++
	}
}

func (c *Context) Abort() {
	c.Index = int8(len(c.Handlers) + 100)
}

func (c *Context) IsAborted() bool {
	return c.Index >= int8(len(c.Handlers)+100)
}

func (c *Context) GetConnection() IConnection {
	return c.conn
}

func (c *Context) GetMsgID() uint32 {
	return c.reqMsg.GetMsgID()
}

func (c *Context) GetRequest() message.IMessage {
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
