package conn

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"

	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/proto"
	"github.com/shuaibizhang/mockserver/internal/server/router"
)

// 引入池化技术，减少频繁创建销毁对象的gc压力
var (
	bufioReaderPool = sync.Pool{
		New: func() interface{} {
			// 使用空的 reader 初始化，防止 NewReader 内部可能的 panic
			// 实际使用时会立即 Reset
			return bufio.NewReader(strings.NewReader(""))
		},
	}
	bufioWriterPool = sync.Pool{
		New: func() interface{} {
			// 使用 io.Discard 初始化
			return bufio.NewWriter(io.Discard)
		},
	}
)

// ConnInfo 连接信息
type ConnInfo struct {
	ConnID     uint32
	Conn       net.Conn
	BufR       *bufio.Reader
	BufW       *bufio.Writer
	RemoteAddr net.Addr
}

type connection struct {
	// 当前连接的socket TCPConn
	Conn *net.TCPConn
	// 当前连接的ID
	ConnID uint32
	// 当前的链接状态
	isClosed bool
	// 告知当前链接已经退出的channel
	ExitChan chan bool
	// 无缓冲管道，用于读写协程之间的通信
	msgChan chan []byte
	// 该链接处理的方法Router
	Router router.IRouter
	// 连接管理器
	ConnMgr IConnManager
	// 读缓冲
	bufReader *bufio.Reader
	// 写缓冲
	bufWriter *bufio.Writer
	// 当前连接使用的协议
	activeProto proto.Protocol
}

func newConnection(connMgr IConnManager, conn *net.TCPConn, connID uint32, router router.IRouter) IConnection {
	c := &connection{
		Conn:     conn,
		ConnID:   connID,
		isClosed: false,
		ExitChan: make(chan bool, 1),
		msgChan:  make(chan []byte),
		Router:   router,
		ConnMgr:  connMgr,
	}

	// 从 Pool 获取 Reader
	if v := bufioReaderPool.Get(); v != nil {
		c.bufReader = v.(*bufio.Reader)
		c.bufReader.Reset(conn)
	} else {
		// Fallback (虽然 New 定义了不应该走到这里)
		c.bufReader = bufio.NewReader(conn)
	}

	// 从 Pool 获取 Writer
	if v := bufioWriterPool.Get(); v != nil {
		c.bufWriter = v.(*bufio.Writer)
		c.bufWriter.Reset(conn)
	} else {
		c.bufWriter = bufio.NewWriter(conn)
	}

	// 将新创建的Conn添加到链接管理中
	c.ConnMgr.Add(c)
	return c
}

// 启动链接，让当前的连接准备开始工作
func (c *connection) Start() {
	// 启动从当前链接中读数据的业务
	go c.startReader()
	// 启动从当前链接中写数据的业务
	go c.startWriter()
}

func (c *connection) Stop() {
	// 已经关闭的话，无需再关闭
	if c.isClosed {
		return
	}

	// 关闭链接
	c.isClosed = true
	c.Conn.Close()

	// 关闭通道，通知所有等待的goroutine（读到0）
	close(c.ExitChan)

	// 将连接从连接管理器中删除
	c.ConnMgr.Remove(c)

	// 注意：Reader/Writer 的回收移交给了 startReader/startWriter，避免竞态条件
}

func (c *connection) GetTCPConnection() *net.TCPConn {
	return c.Conn
}

func (c *connection) GetConnID() uint32 {
	return c.ConnID
}

func (c *connection) RemoteAddr() net.Addr {
	return c.Conn.RemoteAddr()
}

func (c *connection) SendMessage(msgID uint32, data []byte) error {
	if c.isClosed {
		return errors.New("connection closed when send msg")
	}
	if c.activeProto == nil {
		return errors.New("protocol not detected yet")
	}

	// 封装 Message
	// msg := message.NewMessage(msgID, data)
	// 修正：这里应该根据 MsgID 和 Data 创建一个 Message 对象，然后由 Protocol 处理
	// Protocol.Pack 可能会做一些额外的事情，例如 HTTP 协议可能会忽略 msgID
	// 但目前的 message.NewMessage 只返回 *Message (TCP)
	// 暂时还是用 NewMessage，具体看 Pack 实现

	// TODO: 这里的 Message 构造可能需要优化，特别是对于 HTTP 这种
	msg := &message.Message{
		ID:     msgID,
		Data:   data,
		Length: uint32(len(data)),
	}

	// Pack
	packData, err := c.activeProto.Pack(context.Background(), msg)

	if err != nil {
		return fmt.Errorf("Pack error msg ID = %d", msgID)
	}

	// Send
	c.msgChan <- packData
	return nil
}

// 修正：增加 SendResponse 接口，用于处理复杂的 IMessage (如 HttpMessage)
func (c *connection) SendResponse(msg message.IMessage) error {
	if c.isClosed {
		return errors.New("connection closed when send response")
	}
	if c.activeProto == nil {
		return errors.New("protocol not detected yet")
	}

	// 使用当前的协议进行打包处理
	packData, err := c.activeProto.Pack(context.Background(), msg)
	if err != nil {
		return err
	}

	// 发送打包后的数据
	c.msgChan <- packData
	return nil
}

func (c *connection) startReader() {
	defer c.Stop()
	defer func() {
		if c.bufReader != nil {
			c.bufReader.Reset(strings.NewReader(""))
			bufioReaderPool.Put(c.bufReader)
			c.bufReader = nil
		}
	}()

	connInfo := &ConnInfo{
		ConnID:     c.ConnID,
		Conn:       c.Conn,
		BufR:       c.bufReader,
		BufW:       c.bufWriter,
		RemoteAddr: c.RemoteAddr(),
	}

	for {
		// 1. Peek 4 bytes to determine protocol
		// 每次循环重新创建一个 Context，或者复用连接的 Context
		ctx := context.Background()

		// 2. 识别协议
		if c.activeProto == nil {
			var matchedProto proto.Protocol
			for _, proto := range c.ConnMgr.GetProtocols() {
				// 这里需要传入 connInfo
				if err := proto.Hit(ctx, connInfo.BufR); err == nil {
					matchedProto = proto
					break
				}
			}

			if matchedProto == nil {
				fmt.Println("No supported protocol found")
				return
			}
			c.activeProto = matchedProto
		}

		for {
			// 3. Unpack 协议解析
			msg, err := c.activeProto.Unpack(ctx, connInfo.BufR, c.ConnMgr.GetMaxMsgLen())
			if err != nil {
				fmt.Println("Unpack error ", err)
				goto CLEANUP
			}

			// 4. 路由分发 (业务逻辑处理)
			// 创建 Context
			// 此时我们有了 conn (c) 和 request message (msg)
			// 注意：这里我们传入 nil 作为 handlers，因为 MsgHandler.Route 会负责填充全局中间件
			// 或者，如果我们将 MsgHandler 的 handlers 暴露出来，也可以在这里传入。
			// 但最好的方式是保持 NewContext 简单，让 Route 方法处理。
			// 可是 NewContext 现在要求 3 个参数。
			// 我们传入 nil，让 MsgHandler.Route 处理。
			ctx1 := router.NewContext(c, msg, nil)

			// 调用 Router 的 Route 方法 (实际上是 MsgHandler.Route)
			// MsgHandler.Route 会调用具体的 Handler，Handler 可能会设置 Response
			if err := c.Router.Route(ctx1); err != nil {
				fmt.Println("Router handle error:", err)
				break
			}

			// 检查并发送响应
			if resp := ctx1.GetResponse(); resp != nil {
				// 调用新增加的 SendResponse 方法
				if err := c.SendResponse(resp); err != nil {
					fmt.Println("Send response error:", err)
					break
				}
			}

			// KeepAlive Check
			if !c.activeProto.IsKeepAlive(ctx) {
				fmt.Println("Protocol requested close")
				goto CLEANUP
			}
		}
	}

CLEANUP:
	// loop end
}

// 写消息Goroutine，用户将把发送给客户端的消息发送给该Goroutine，由该Goroutine专门负责发送给客户端
func (c *connection) startWriter() {
	fmt.Println("[Writer Goroutine is running]")
	defer func() {
		fmt.Println(c.RemoteAddr().String(), "[conn Writer exit!]")
		// 回收 Writer 到 Pool，避免 Stop 中的竞态
		if c.bufWriter != nil {
			c.bufWriter.Reset(io.Discard)
			bufioWriterPool.Put(c.bufWriter)
			c.bufWriter = nil
		}
	}()

	for {
		select {
		case data := <-c.msgChan:
			// 有数据要写给客户端
			if _, err := c.bufWriter.Write(data); err != nil {
				fmt.Println("Send Data error:, ", err, " Conn Writer exit")
				return
			}
			if err := c.bufWriter.Flush(); err != nil {
				fmt.Println("Flush Data error:, ", err, " Conn Writer exit")
				return
			}
		case <-c.ExitChan:
			// conn已经关闭
			return
		}
	}
}
