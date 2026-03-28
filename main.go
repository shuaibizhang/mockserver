package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strconv"

	"github.com/shuaibizhang/mockserver/internal/config"
	data_template_store "github.com/shuaibizhang/mockserver/internal/data_template/store"
	interface_store "github.com/shuaibizhang/mockserver/internal/interface/store"
	"github.com/shuaibizhang/mockserver/internal/mock"
	module_store "github.com/shuaibizhang/mockserver/internal/module/store"
	req_rule_store "github.com/shuaibizhang/mockserver/internal/req_rule/store"
	resp_rule_store "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/excutor"
	respgenerator "github.com/shuaibizhang/mockserver/internal/rule_engine/resp-generator"
	resptemplateloader "github.com/shuaibizhang/mockserver/internal/rule_engine/resp-template-loader"
	rulematcher "github.com/shuaibizhang/mockserver/internal/rule_engine/rule-matcher"
	ruleprovider "github.com/shuaibizhang/mockserver/internal/rule_engine/rule-provider"
	"github.com/shuaibizhang/mockserver/internal/runpy"
	"github.com/shuaibizhang/mockserver/internal/server"
	"github.com/shuaibizhang/mockserver/internal/server/api/grpc"
	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/router"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store/db"
	"github.com/shuaibizhang/mockserver/internal/store/redis"
)

var (
	configPath = flag.String("c", "./conf/dev.toml", "config file path")
)

func main() {
	// 初始化配置
	flag.Parse()
	if configPath == nil || *configPath == "" {
		panic("config path is empty")
	}
	config.Init(*configPath)

	// 初始化数据库
	mysqlConfig := config.GetConfig().MysqlConfig
	database, err := db.Open(&mysqlConfig)
	if err != nil {
		panic(fmt.Sprintf("open mysql failed, err: %v", err))
	}
	dbStore := store.NewStore(database)

	// 初始化 runpy 组件
	runpy.Init(dbStore)

	// 初始化 Redis
	redisConfig := config.GetConfig().RedisConfig
	redis.Init(&redisConfig)

	// 1. 创建 RuleEngineServer (自动Mock流量 - 支持任意协议)
	ruleEngineSvr := server.NewServer(
		config.GetConfig().TcpRuleEngineServer.Name,
		config.GetConfig().TcpRuleEngineServer.IPVersion,
		config.GetConfig().TcpRuleEngineServer.IP,
		config.GetConfig().TcpRuleEngineServer.Port,
		config.GetConfig().TcpRuleEngineServer,
	)

	// 初始化 RuleExecutor
	moduleStore := module_store.NewModule(dbStore)
	interfaceStore := interface_store.NewAPIInterface(dbStore)
	reqRuleStore := req_rule_store.NewReqRule(dbStore)
	respRuleStore := resp_rule_store.NewRespRule(dbStore)
	dataTemplateStore := data_template_store.NewDataTemplate(dbStore)

	contextInitor := contextinitor.NewDefaultRuleEngineContextInitor(moduleStore, interfaceStore)
	ruleProvider := ruleprovider.NewDefaultRuleProvider(interfaceStore, reqRuleStore)
	ruleMatcherChain := rulematcher.NewRuleMatcherChain(rulematcher.DefaultMatcher)
	responseTemplateLoader := resptemplateloader.NewDefaultResponseTemplateLoader(respRuleStore, dataTemplateStore)
	responseGenerator := respgenerator.NewDefaultResponseGenerator()

	ruleExecutor := excutor.NewRuleExecutor(
		contextInitor,
		ruleProvider,
		ruleMatcherChain,
		responseTemplateLoader,
		responseGenerator,
	)

	ruleEngineMock := mock.NewRuleEngineMock(ruleExecutor)
	staticMock := mock.NewTempStaticMock()

	// 注册处理自动 Mock 流量的 Router (归一化后的通用 Router，匹配所有协议)
	ruleEngineSvr.AddRouter(message.MsgID_ANY, router.NewMockRequestRouter(staticMock, ruleEngineMock))

	// 2. 创建 MockLinkServer (http手动调试 Mock)
	mockLinkSvr := server.NewServer(
		config.GetConfig().TcpMockLinkServer.Name,
		config.GetConfig().TcpMockLinkServer.IPVersion,
		config.GetConfig().TcpMockLinkServer.IP,
		config.GetConfig().TcpMockLinkServer.Port,
		config.GetConfig().TcpMockLinkServer,
	)

	// 使用 HttpRouter 实现多路径分发
	httpRouter := router.NewHttpRouter()
	// 注册处理 Mock 流量的 Router (路径格式: /:module_id/:interface_id/*path)
	httpRouter.Bind("/", router.NewMockLinkRequestRouter(moduleStore, interfaceStore, ruleEngineMock))

	// 注册处理 Mock 流量的 Router
	mockLinkSvr.AddRouter(message.MsgID_HTTP, httpRouter)

	// 3. 创建 APIServer (gRPC/HTTP API 控制面)
	apiSvr := grpc.NewAPIServer(
		strconv.Itoa(config.GetConfig().ServerConfig.GrpcPort),
		strconv.Itoa(config.GetConfig().ServerConfig.HttpPort),
		dbStore,
	)

	// 4. 启动所有服务器
	go func() {
		if err := apiSvr.Run(context.Background()); err != nil {
			log.Fatalf("api server run failed: %v", err)
		}
	}()

	ruleEngineSvr.Start()
	mockLinkSvr.Start()

	// 阻塞，等待退出
	select {}
}
