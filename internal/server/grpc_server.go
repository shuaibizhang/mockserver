package server

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net"
// 	"net/http"

// 	data_templatepb "github.com/shuaibizhang/mockserver/idl/data_template"
// 	ifacepb "github.com/shuaibizhang/mockserver/idl/iface"
// 	mockpb "github.com/shuaibizhang/mockserver/idl/mock"
// 	mock_rulepb "github.com/shuaibizhang/mockserver/idl/mock_rule"
// 	modulepb "github.com/shuaibizhang/mockserver/idl/module"
// 	req_rulepb "github.com/shuaibizhang/mockserver/idl/req_rule"
// 	resp_rulepb "github.com/shuaibizhang/mockserver/idl/resp_rule"

// 	data_templatesvc "github.com/shuaibizhang/mockserver/internal/data_template/service"
// 	data_templatestore "github.com/shuaibizhang/mockserver/internal/data_template/store"
// 	ifacesvc "github.com/shuaibizhang/mockserver/internal/iface/service"
// 	ifacestore "github.com/shuaibizhang/mockserver/internal/iface/store"
// 	"github.com/shuaibizhang/mockserver/internal/mock"
// 	mock_rulesvc "github.com/shuaibizhang/mockserver/internal/mock_rule/service"
// 	moduleSvc "github.com/shuaibizhang/mockserver/internal/module/service"
// 	modulestore "github.com/shuaibizhang/mockserver/internal/module/store"
// 	req_rulesvc "github.com/shuaibizhang/mockserver/internal/req_rule/service"
// 	req_rulestore "github.com/shuaibizhang/mockserver/internal/req_rule/store"
// 	resp_rulesvc "github.com/shuaibizhang/mockserver/internal/resp_rule/service"
// 	resp_rulestore "github.com/shuaibizhang/mockserver/internal/resp_rule/store"

// 	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
// 	"google.golang.org/grpc"
// 	"google.golang.org/grpc/credentials/insecure"

// 	"github.com/shuaibizhang/mockserver/internal/server/interceptor"
// )

// func StartGrpcServer(
// 	grpcPort int,
// 	httpPort int,
// 	moduleStore modulestore.IModuleStore,
// 	respRuleStore resp_rulestore.IRespRule,
// 	reqRuleStore req_rulestore.IReqRule,
// 	ifaceStore ifacestore.IInterface,
// 	dataTemplateStore data_templatestore.IDataTemplate,
// ) {
// 	grpcAddr := fmt.Sprintf(":%d", grpcPort)
// 	httpAddr := fmt.Sprintf(":%d", httpPort)

// 	// Start gRPC server
// 	lis, err := net.Listen("tcp", grpcAddr)
// 	if err != nil {
// 		log.Fatalf("failed to listen: %v", err)
// 	}
// 	s := grpc.NewServer(
// 		grpc.UnaryInterceptor(interceptor.TraceServerInterceptor()),
// 	)

// 	// Register services
// 	mockpb.RegisterMockServiceServer(s, &mock.MockService{})
// 	modulepb.RegisterModuleServiceServer(s, moduleSvc.NewModuleService(moduleStore))

// 	// Create service instances for mock_rule composition
// 	respSvc := resp_rulesvc.NewRespRuleService(respRuleStore)
// 	reqSvc := req_rulesvc.NewReqRuleService(reqRuleStore)
// 	dataTemplateSvc := data_templatesvc.NewDataTemplateService(dataTemplateStore)

// 	// Register individual services
// 	resp_rulepb.RegisterRespRuleServiceServer(s, respSvc)
// 	req_rulepb.RegisterReqRuleServiceServer(s, reqSvc)
// 	data_templatepb.RegisterDataTemplateServiceServer(s, dataTemplateSvc)

// 	// Register aggregated MockRuleService
// 	mockRuleSvc := mock_rulesvc.NewMockRuleService(reqSvc, respSvc, dataTemplateSvc)
// 	mock_rulepb.RegisterMockRuleServiceServer(s, mockRuleSvc)

// 	ifacepb.RegisterInterfaceServiceServer(s, ifacesvc.NewInterfaceService(ifaceStore))

// 	go func() {
// 		fmt.Printf("Starting gRPC server on %s\n", grpcAddr)
// 		if err := s.Serve(lis); err != nil {
// 			log.Fatalf("failed to serve: %v", err)
// 		}
// 	}()

// 	// Start HTTP Gateway
// 	go func() {
// 		ctx := context.Background()
// 		ctx, cancel := context.WithCancel(ctx)
// 		defer cancel()

// 		mux := runtime.NewServeMux()
// 		opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

// 		// Register Gateway handlers
// 		err := mockpb.RegisterMockServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register mock gateway: %v", err)
// 		}
// 		err = modulepb.RegisterModuleServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register module gateway: %v", err)
// 		}
// 		err = resp_rulepb.RegisterRespRuleServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register resp_rule gateway: %v", err)
// 		}
// 		err = req_rulepb.RegisterReqRuleServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register req_rule gateway: %v", err)
// 		}
// 		err = mock_rulepb.RegisterMockRuleServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register mock_rule gateway: %v", err)
// 		}
// 		err = ifacepb.RegisterInterfaceServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register iface gateway: %v", err)
// 		}
// 		err = data_templatepb.RegisterDataTemplateServiceHandlerFromEndpoint(ctx, mux, "localhost"+grpcAddr, opts)
// 		if err != nil {
// 			log.Fatalf("failed to register data_template gateway: %v", err)
// 		}

// 		fmt.Printf("Starting HTTP Gateway on %s\n", httpAddr)
// 		if err := http.ListenAndServe(httpAddr, mockMiddleware(mux)); err != nil {
// 			log.Fatalf("failed to serve http: %v", err)
// 		}
// 	}()
// }

// func mockMiddleware(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		ruleID := r.Header.Get("X-Mock-Rule-Id")
// 		if ruleID != "" {
// 			// Found a rule via Header
// 			mockHandler := mock.NewTempStaticMock()

// 			bodyBytes, _ := io.ReadAll(r.Body)
// 			r.Body.Close()

// 			mockReq := mock.MockRuleReq{
// 				MockRuleID: ruleID,
// 				Url:        r.URL.Path,
// 				Query:      r.URL.RawQuery,
// 				Req:        string(bodyBytes),
// 				Headers:    make(map[string]interface{}),
// 			}

// 			// Fill headers map
// 			for k, v := range r.Header {
// 				if len(v) > 0 {
// 					mockReq.Headers[k] = v[0]
// 				}
// 			}

// 			resp, err := mockHandler.Mock(mockReq)
// 			if err == nil {
// 				// Return mocked response
// 				w.Header().Set("Content-Type", "application/json")
// 				w.WriteHeader(resp.Status)

// 				var body []byte
// 				if s, ok := resp.Resp.(string); ok {
// 					body = []byte(s)
// 				} else {
// 					body, _ = json.Marshal(resp.Resp)
// 				}
// 				w.Write(body)
// 				return
// 			}

// 			// If Header-based rule lookup failed, return 404
// 			w.Header().Set("Content-Type", "application/json")
// 			w.WriteHeader(http.StatusNotFound)
// 			w.Write([]byte(`{"error": "Mock rule not found via header"}`))
// 			return
// 		}

// 		next.ServeHTTP(w, r)
// 	})
// }
