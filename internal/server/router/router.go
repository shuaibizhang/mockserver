package router

// IRouter 路由接口
type IRouter interface {
	PreHandle(ctx IContext)
	Handle(ctx IContext)
	PostHandle(ctx IContext)
	// Route 路由分发
	Route(ctx IContext) error

	// Middleware
	Use(handlers ...HandlerFunc)
}

// BaseRouter 基础路由实现，所有自定义路由继承该结构体
type BaseRouter struct{}

// PreHandle 在处理conn业务之前的钩子方法
func (b *BaseRouter) PreHandle(ctx IContext) {}

// Handle 处理conn业务的主方法
func (b *BaseRouter) Handle(ctx IContext) {}

// PostHandle 在处理conn业务之后的钩子方法
func (b *BaseRouter) PostHandle(ctx IContext) {}

// Route 路由分发
func (b *BaseRouter) Route(ctx IContext) error {
	b.PreHandle(ctx)
	b.Handle(ctx)
	b.PostHandle(ctx)
	return nil
}

// Use 注册路由级别的中间件
func (b *BaseRouter) Use(handlers ...HandlerFunc) {}
