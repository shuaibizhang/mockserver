package acceptor

import (
	"fmt"
	"net"
)

// IAcceptor 连接接收器接口
// 对应 Reactor 模型中的 Acceptor，负责监听和建立连接
type IAcceptor interface {
	Start()
	Stop()
	SetHandler(handler func(net.Conn))
}

// Acceptor 连接接收器实现
type Acceptor struct {
	IP        string
	Port      int
	IPVersion string
	Listener  *net.TCPListener
	handler   func(net.Conn) // 连接处理回调
	exitChan  chan struct{}  // 控制是否退出
}

func NewAcceptor(ipVersion, ip string, port int) IAcceptor {
	return &Acceptor{
		IP:        ip,
		Port:      port,
		IPVersion: ipVersion,
		exitChan:  make(chan struct{}),
	}
}

// SetHandler 设置连接处理回调
func (a *Acceptor) SetHandler(handler func(net.Conn)) {
	a.handler = handler
}

// Start 启动Acceptor，开始监听连接，并分发处理
func (a *Acceptor) Start() {
	go func() {
		// 获取tcp地址
		addr, err := net.ResolveTCPAddr(a.IPVersion, fmt.Sprintf("%s:%d", a.IP, a.Port))
		if err != nil {
			fmt.Printf("[Acceptor] ResolveTCPAddr err: %v\n", err)
			return
		}

		// 监听tcp链接
		listener, err := net.ListenTCP(a.IPVersion, addr)
		if err != nil {
			fmt.Printf("[Acceptor] ListenTCP err: %v\n", err)
			return
		}
		a.Listener = listener
		fmt.Printf("[Acceptor] Start listening on %s:%d\n", a.IP, a.Port)

		for {
			select {
			// 监听是否退出
			case <-a.exitChan:
				return
			default:
				// 接受新连接
				conn, err := a.Listener.AcceptTCP()
				if err != nil {
					// 暂时忽略错误，继续接收
					if ne, ok := err.(net.Error); ok && ne.Temporary() {
						fmt.Printf("[Acceptor] AcceptTCP temporary error: %v\n", err)
						continue
					}
					// 只有在非临时错误（如Listener关闭）时才可能退出循环
					// 但为了避免在Stop调用时刷屏，这里配合 exitChan 使用
					// 如果 Listener 被 Close，Accept 会返回错误，此时检查 exitChan
					select {
					case <-a.exitChan:
						return
					default:
						fmt.Printf("[Acceptor] AcceptTCP err: %v\n", err)
						continue
					}
				}

				// 异步处理新连接，避免阻塞 Accept 循环
				if a.handler != nil {
					// 异步分发，dispatch。
					go a.handler(conn)
				} else {
					fmt.Println("[Acceptor] No handler set, closing connection")
					conn.Close()
				}
			}
		}
	}()
}

func (a *Acceptor) Stop() {
	fmt.Println("[Acceptor] Stop...")
	close(a.exitChan)
	if a.Listener != nil {
		a.Listener.Close()
	}
}
