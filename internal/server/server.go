package server

import (
	"fmt"
	"net"

	"github.com/shuaibizhang/mockserver/internal/server/acceptor"
	serverCfg "github.com/shuaibizhang/mockserver/internal/server/config"
	zconn "github.com/shuaibizhang/mockserver/internal/server/conn"
	"github.com/shuaibizhang/mockserver/internal/server/proto"
	"github.com/shuaibizhang/mockserver/internal/server/router"
)

type IServer interface {
	// Start 启动服务器方法
	Start()
	// Stop 停止服务器方法
	Stop()
	// Serve 运行服务器方法
	Serve()
	// AddRouter 添加一个路由方法，供客户端的链接处理使用
	AddRouter(msgID uint32, r router.IRouter)
	// GetConnMgr 获取连接管理器
	GetConnMgr() zconn.IConnManager
	// Use 注册全局中间件
	Use(handlers ...router.HandlerFunc)
}

type server struct {
	Name      string             // 服务器名称
	IPVersion string             // 服务器IP版本
	IP        string             // 服务器IP
	Port      int                // 服务器端口
	MsgRouter router.IRouter     // 当前Server的路由，职责：处理业务逻辑
	ConnMgr   zconn.IConnManager // 当前Server的连接管理器，职责：处理链接
	Acceptor  acceptor.IAcceptor // 连接接收器 (Reactor: Acceptor)
}

func NewServer(name string, ipVersion string, ip string, port int, config serverCfg.Config) IServer {
	s := &server{
		Name:      name,
		IPVersion: ipVersion,
		IP:        ip,
		Port:      port,
		MsgRouter: router.NewMsgHandler(config.WorkerPoolSize, config.MaxWorkerTaskLen),
		ConnMgr:   zconn.NewConnManager(),
		Acceptor:  acceptor.NewAcceptor(ipVersion, ip, port),
	}

	// 设置最大消息长度
	s.ConnMgr.SetMaxMsgLen(config.MaxMsgLen)
	// 添加可以处理的协议
	s.ConnMgr.AddProtocol(&proto.HttpProtocol{})
	s.ConnMgr.AddProtocol(&proto.ZinxProtocol{})

	return s
}

func (s *server) Start() {
	fmt.Printf("[START] Server Name: %s, Listen on IP: %s, Port: %d\n", s.Name, s.IP, s.Port)
	// 异步启动服务器，不阻塞
	go func() {
		s.start()
	}()
}

// 启动服务器
func (s *server) start() {
	// 1. 启动 WorkerPool (Handler)
	if msgHandler, ok := s.MsgRouter.(router.IMsgHandler); ok {
		msgHandler.StartWorkerPool()
	}

	// 2. 启动 Acceptor (Main Reactor)
	// 派发连接处理回调
	s.Acceptor.SetHandler(s.newConnectionHandler)
	s.Acceptor.Start()
}

// 处理新连接的回调
func (s *server) newConnectionHandler(conn net.Conn) {
	// 处理连接 (Start Sub Reactor)
	// Connection 内部会启动 Read/Write 循环，相当于 IO Reactor
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		// 使用 ConnMgr 处理连接 (创建、添加、启动)
		s.ConnMgr.HandleConnection(tcpConn, s.MsgRouter)
	}
}

// 停止服务器，清理资源
func (s *server) Stop() {
	// 将一些服务器的资源、状态或者一些已经开辟的链接信息 进行停止或者回收
	fmt.Println("[STOP] Zinx server , name ", s.Name)
	s.ConnMgr.ClearConn()
}

// 运行服务器
func (s *server) Serve() {
	// 异步启动服务器，不阻塞
	s.Start()

	// 阻塞，做一些额外的工作
	select {}
}

func (s *server) GetConnMgr() zconn.IConnManager {
	return s.ConnMgr
}

// GetProtocols 获取支持的协议列表 (Removed, as it is no longer in IServer)

// AddRouter 添加一个路由方法，供客户端的链接处理使用
func (s *server) AddRouter(msgID uint32, r router.IRouter) {
	if msgHandler, ok := s.MsgRouter.(router.IMsgHandler); ok {
		msgHandler.AddRouter(msgID, r)
	} else {
		panic("Current Router is not IMsgHandler, cannot AddRouter!")
	}
}

// Use 注册全局中间件
func (s *server) Use(handlers ...router.HandlerFunc) {
	if msgHandler, ok := s.MsgRouter.(router.IMsgHandler); ok {
		msgHandler.Use(handlers...)
	}
}
