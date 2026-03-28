package router

import (
	"fmt"
	"sort"
	"strings"

	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// HttpRouter 实现 IRouter 接口，提供基于 HTTP Path 的分发功能
type HttpRouter struct {
	BaseRouter
	// 路由表：Path -> 具体的 IRouter
	routes map[string]IRouter
	// 路径列表，按长度降序排序，用于前缀匹配
	sortedPaths []string
}

func NewHttpRouter() *HttpRouter {
	return &HttpRouter{
		routes:      make(map[string]IRouter),
		sortedPaths: make([]string, 0),
	}
}

// Bind 将指定的 Path 绑定到一个 IRouter 上
func (hr *HttpRouter) Bind(path string, router IRouter) {
	hr.routes[path] = router
	hr.sortedPaths = append(hr.sortedPaths, path)
	// 按路径长度降序排序，确保最长匹配优先
	sort.Slice(hr.sortedPaths, func(i, j int) bool {
		return len(hr.sortedPaths[i]) > len(hr.sortedPaths[j])
	})
	fmt.Printf("Bind Http Path: %s\n", path)
}

// Handle 实现了 IRouter 的核心逻辑：二级分发
func (hr *HttpRouter) Handle(ctx IContext) {
	msg := ctx.GetRequest()
	httpMsg, ok := msg.(*message.HttpMessage)
	if !ok {
		fmt.Println("Error: Expected HttpMessage in HttpRouter")
		return
	}

	path := httpMsg.Request.URL.Path
	var matchedRouter IRouter

	// 1. 优先尝试精确匹配
	if r, ok := hr.routes[path]; ok {
		matchedRouter = r
	} else {
		// 2. 尝试前缀匹配 (最长前缀优先)
		// 确保是按路径段匹配，例如 /mock 不应该匹配 /mocking
		for _, p := range hr.sortedPaths {
			if p == "/" {
				matchedRouter = hr.routes[p]
				break
			}
			// 检查是否为前缀且紧跟 / 或结束
			if strings.HasPrefix(path, p) {
				if len(path) == len(p) || path[len(p)] == '/' {
					matchedRouter = hr.routes[p]
					break
				}
			}
		}
	}

	if matchedRouter != nil {
		// 执行子路由的生命周期
		matchedRouter.PreHandle(ctx)
		matchedRouter.Handle(ctx)
		matchedRouter.PostHandle(ctx)
	} else {
		fmt.Printf("404 Not Found: %s\n", path)
		// TODO: 可以在这里设置 404 响应
	}
}
