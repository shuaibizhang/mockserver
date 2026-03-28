package grpc

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"

	mockserver "github.com/shuaibizhang/mockserver/idl"
	"github.com/shuaibizhang/mockserver/internal/controller"
	data_template_store "github.com/shuaibizhang/mockserver/internal/data_template/store"
	interface_store "github.com/shuaibizhang/mockserver/internal/interface/store"
	module_store "github.com/shuaibizhang/mockserver/internal/module/store"
	req_rule_store "github.com/shuaibizhang/mockserver/internal/req_rule/store"
	resp_rule_store "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	"github.com/shuaibizhang/mockserver/internal/service"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

type APIServer struct {
	grpcPort string
	httpPort string
	dbStore  *store.Store
}

func NewAPIServer(grpcPort, httpPort string, dbStore *store.Store) *APIServer {
	return &APIServer{
		grpcPort: grpcPort,
		httpPort: httpPort,
		dbStore:  dbStore,
	}
}

func (s *APIServer) Run(ctx context.Context) error {
	// 1. 初始化 Store
	mStore := module_store.NewModule(s.dbStore)
	iStore := interface_store.NewAPIInterface(s.dbStore)
	reqStore := req_rule_store.NewReqRule(s.dbStore)
	respStore := resp_rule_store.NewRespRule(s.dbStore)
	dtStore := data_template_store.NewDataTemplate(s.dbStore)

	// 2. 初始化 Service
	svc := service.NewMockServerService(mStore, iStore, reqStore, respStore, dtStore, s.dbStore.Logger())

	// 3. 初始化 Controller
	ctrl := controller.NewMockServerController(svc)

	// 4. 启动 gRPC Server
	lis, err := net.Listen("tcp", ":"+s.grpcPort)
	if err != nil {
		return fmt.Errorf("failed to listen grpc: %v", err)
	}

	grpcServer := grpc.NewServer()
	mockserver.RegisterMockServerServer(grpcServer, ctrl)

	go func() {
		fmt.Printf("gRPC server listening at %v\n", lis.Addr())
		if err := grpcServer.Serve(lis); err != nil {
			fmt.Printf("grpc serve error: %v\n", err)
		}
	}()

	// 5. 启动 gRPC-Gateway
	mux := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{
				UseProtoNames:   true, // 使用 proto 定义的字段名 (snake_case)
				EmitUnpopulated: true, // 即使是默认值也序列化
			},
			UnmarshalOptions: protojson.UnmarshalOptions{
				DiscardUnknown: true,
			},
		}),
	)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	err = mockserver.RegisterMockServerHandlerFromEndpoint(ctx, mux, "localhost:"+s.grpcPort, opts)
	if err != nil {
		return fmt.Errorf("failed to register gateway: %v", err)
	}

	// 6. 添加 CORS 支持并启动
	corsHandler := func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

			// 处理 CORS 预检请求 (Preflight Request)
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			h.ServeHTTP(w, r)
		})
	}

	httpServer := &http.Server{
		Addr:    ":" + s.httpPort,
		Handler: corsHandler(mux),
	}

	fmt.Printf("HTTP server (Gateway) listening at %v\n", httpServer.Addr)
	return httpServer.ListenAndServe()
}
