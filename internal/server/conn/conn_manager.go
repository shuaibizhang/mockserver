package conn

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/proto"
	"github.com/shuaibizhang/mockserver/internal/server/router"
)

// IConnection 定义连接接口
// 暴露给外部模块使用的连接接口
type IConnection interface {
	Start()
	Stop()
	GetTCPConnection() *net.TCPConn
	GetConnID() uint32
	RemoteAddr() net.Addr
	SendMessage(msgID uint32, data []byte) error
	SendResponse(msg message.IMessage) error
}

// IConnManager 连接管理模块抽象层
type IConnManager interface {
	Add(conn IConnection)                   // 添加链接
	Remove(conn IConnection)                // 删除连接
	Get(connID uint32) (IConnection, error) // 利用ConnID获取链接
	Len() int                               // 获取当前连接
	ClearConn()                             // 删除并停止所有链接
	// HandleConnection 处理新连接 (创建、添加、启动)
	HandleConnection(conn *net.TCPConn, router router.IRouter)
	// SetProtocols 设置支持的协议列表
	SetProtocols(protocols []proto.Protocol)
	// GetProtocols 获取支持的协议列表
	GetProtocols() []proto.Protocol
	// SetMaxMsgLen 设置最大消息长度
	SetMaxMsgLen(maxMsgLen uint32)
	// GetMaxMsgLen 获取最大消息长度
	GetMaxMsgLen() uint32
	// AddProtocol 添加协议处理
	AddProtocol(protocol proto.Protocol)
}

// ConnManager 连接管理模块
type ConnManager struct {
	connections map[uint32]IConnection // 管理的连接信息
	connLock    sync.RWMutex           // 读写连接的读写锁
	protocols   []proto.Protocol       // 支持的协议列表
	cID         uint64                 // 连接ID生成器 (Atomic)
	maxMsgLen   uint32                 // 最大消息长度
}

// NewConnManager 创建一个连接管理
func NewConnManager() *ConnManager {
	return &ConnManager{
		connections: make(map[uint32]IConnection),
		protocols:   make([]proto.Protocol, 0),
	}
}

func (connMgr *ConnManager) AddProtocol(protocol proto.Protocol) {
	connMgr.protocols = append(connMgr.protocols, protocol)
}

// SetMaxMsgLen 设置最大消息长度
func (connMgr *ConnManager) SetMaxMsgLen(maxMsgLen uint32) {
	connMgr.maxMsgLen = maxMsgLen
}

// GetMaxMsgLen 获取最大消息长度
func (connMgr *ConnManager) GetMaxMsgLen() uint32 {
	return connMgr.maxMsgLen
}

// SetProtocols 设置支持的协议列表
func (connMgr *ConnManager) SetProtocols(protocols []proto.Protocol) {
	connMgr.protocols = protocols
}

// GetProtocols 获取支持的协议列表
func (connMgr *ConnManager) GetProtocols() []proto.Protocol {
	return connMgr.protocols
}

// HandleConnection 处理新连接
func (connMgr *ConnManager) HandleConnection(tcpConn *net.TCPConn, router router.IRouter) {
	// 使用原子操作生成唯一的 ConnID
	connID := atomic.AddUint64(&connMgr.cID, 1)

	// 创建连接
	// 注意：Connection 现在不再依赖 Server，而是依赖 ConnManager
	conn := newConnection(connMgr, tcpConn, uint32(connID), router)

	// 启动连接
	conn.Start()
}

// Add 添加链接
func (connMgr *ConnManager) Add(conn IConnection) {
	// 保护共享资源Map 加写锁
	connMgr.connLock.Lock()
	defer connMgr.connLock.Unlock()

	// 将conn连接添加到ConnMananger中
	connMgr.connections[conn.GetConnID()] = conn

	fmt.Println("connection add to ConnManager successfully: conn num = ", connMgr.Len())
}

// Remove 删除连接
func (connMgr *ConnManager) Remove(conn IConnection) {
	// 保护共享资源Map 加写锁
	connMgr.connLock.Lock()
	defer connMgr.connLock.Unlock()

	// 删除连接信息
	delete(connMgr.connections, conn.GetConnID())

	fmt.Println("connection Remove ConnID=", conn.GetConnID(), " successfully: conn num = ", connMgr.Len())
}

// Get 利用ConnID获取链接
func (connMgr *ConnManager) Get(connID uint32) (IConnection, error) {
	// 保护共享资源Map 加读锁
	connMgr.connLock.RLock()
	defer connMgr.connLock.RUnlock()

	if conn, ok := connMgr.connections[connID]; ok {
		return conn, nil
	} else {
		return nil, errors.New("connection not found")
	}
}

// Len 获取当前连接
func (connMgr *ConnManager) Len() int {
	return len(connMgr.connections)
}

// ClearConn 删除并停止所有链接
func (connMgr *ConnManager) ClearConn() {
	// 保护共享资源Map 加写锁
	connMgr.connLock.Lock()
	defer connMgr.connLock.Unlock()

	// 停止并删除全部的连接信息
	for connID, conn := range connMgr.connections {
		// 停止
		conn.Stop()
		// 删除
		delete(connMgr.connections, connID)
	}

	fmt.Println("Clear All Connections successfully: conn num = ", connMgr.Len())
}
