package router

import (
	"fmt"

	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// IMsgHandler 消息处理器
type IMsgHandler interface {
	IRouter
	AddRouter(msgID uint32, router IRouter)
	StartWorkerPool()
	SendMsgToTaskQueue(ctx IContext)
	Use(handlers ...HandlerFunc)
}

type MsgHandler struct {
	Apis             map[uint32]IRouter
	WorkerPoolSize   uint32
	TaskQueue        []chan IContext
	MaxWorkerTaskLen uint32
	// Global middleware
	handlers []HandlerFunc
}

func NewMsgHandler(workerPoolSize uint32, maxWorkerTaskLen uint32) *MsgHandler {
	return &MsgHandler{
		Apis:             make(map[uint32]IRouter),
		WorkerPoolSize:   workerPoolSize,
		TaskQueue:        make([]chan IContext, workerPoolSize),
		MaxWorkerTaskLen: maxWorkerTaskLen,
		handlers:         make([]HandlerFunc, 0),
	}
}

func (mh *MsgHandler) Use(handlers ...HandlerFunc) {
	mh.handlers = append(mh.handlers, handlers...)
}

func (mh *MsgHandler) PreHandle(ctx IContext) {
}

func (mh *MsgHandler) Handle(ctx IContext) {
}

func (mh *MsgHandler) PostHandle(ctx IContext) {
}

func (mh *MsgHandler) AddRouter(msgID uint32, router IRouter) {
	// 1 判断当前msg绑定的API处理方法是否已经存在
	if _, ok := mh.Apis[msgID]; ok {
		panic(fmt.Sprintf("repeated api , msgID = %d", msgID))
	}
	// 2 添加msg与api的绑定关系
	mh.Apis[msgID] = router
	fmt.Printf("Add api msgID = %d\n", msgID)
}

// Route 实现 IRouter 接口的 Route 方法
func (mh *MsgHandler) Route(ctx IContext) error {
	// 1. 查找对应的 Router
	handler, ok := mh.Apis[ctx.GetMsgID()]
	if !ok {
		// 尝试查找兜底路由 MsgID_ANY
		handler, ok = mh.Apis[message.MsgID_ANY]
		if !ok {
			fmt.Printf("api msgID = %d (and ANY) is not FOUND!\n", ctx.GetMsgID())
			return nil
		}
	}

	// 2. 构造中间件链：Global Middleware -> Router Handler
	// 为了支持 Next() 机制，我们将 Router 的生命周期封装为一个 HandlerFunc
	finalHandler := func(c IContext) {
		handler.PreHandle(c)
		if !c.IsAborted() {
			handler.Handle(c)
		}
		if !c.IsAborted() {
			handler.PostHandle(c)
		}
	}

	// 3. 设置中间件链到 Context
	if c, ok := ctx.(*Context); ok {
		chain := make([]HandlerFunc, 0, len(mh.handlers)+1)
		chain = append(chain, mh.handlers...)
		chain = append(chain, finalHandler)
		c.Handlers = chain
		c.Index = -1
	}

	// 4. 根据是否启用工作池，决定是立即执行还是交给 Worker
	if mh.WorkerPoolSize > 0 {
		// 将消息交给 Worker 处理
		mh.SendMsgToTaskQueue(ctx)
	} else {
		// 立即在当前协程执行
		ctx.Next()

		// 检查是否有响应并自动发送 (同步模式)
		if resp := ctx.GetResponse(); resp != nil {
			if err := ctx.GetConnection().SendResponse(resp); err != nil {
				fmt.Println("Sync send response error:", err)
			}
		}
	}

	return nil
}

// 启动一个Worker工作流程
func (mh *MsgHandler) StartOneWorker(workerID int, taskQueue chan IContext) {
	fmt.Println("Worker ID = ", workerID, " is started.")
	for {
		select {
		// 如果有消息过来，出列的就是一个客户端的Request，执行当前Request所绑定的业务
		case request := <-taskQueue:
			// 执行中间件链
			request.Next()

			// 检查是否有响应并自动发送 (对于异步 Worker 模式)
			if resp := request.GetResponse(); resp != nil {
				if err := request.GetConnection().SendResponse(resp); err != nil {
					fmt.Println("Worker send response error:", err)
				}
			}
		}
	}
}

// StartWorkerPool 启动Worker工作池
func (mh *MsgHandler) StartWorkerPool() {
	// 遍历需要启动worker的数量，依此启动
	for i := 0; i < int(mh.WorkerPoolSize); i++ {
		// 一个worker被启动
		// 给当前worker对应的任务队列开辟空间
		mh.TaskQueue[i] = make(chan IContext, mh.MaxWorkerTaskLen)
		// 启动当前Worker，阻塞的等待轮询监听Channel：TaskQueue
		go mh.StartOneWorker(i, mh.TaskQueue[i])
	}
}

// SendMsgToTaskQueue 将消息交给TaskQueue,由Worker进行处理
func (mh *MsgHandler) SendMsgToTaskQueue(ctx IContext) {
	// 根据ConnID来分配当前的连接应该由哪个worker负责处理
	// 轮询的平均分配法则
	// 得到需要处理此条连接的workerID
	workerID := ctx.GetConnection().GetConnID() % mh.WorkerPoolSize
	fmt.Println("Add ConnID=", ctx.GetConnection().GetConnID(), " request msgID=", ctx.GetMsgID(), "to workerID=", workerID)
	// 将请求消息发送给任务队列
	mh.TaskQueue[workerID] <- ctx
}
