package router

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	ifStore "github.com/shuaibizhang/mockserver/internal/interface/store"
	"github.com/shuaibizhang/mockserver/internal/mock"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	moduleStore "github.com/shuaibizhang/mockserver/internal/module/store"
	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// MockLinkRequestRouter 处理基于路径的 Mock 业务请求
// 1. /:module_id/:interface_id/:mock_rule_id/*path (精准匹配对应的mock规则)
// 2. /:module_id/:interface_id/*path (获取这个模块、接口对应的mock规则，根据流量特征进行匹配)
type MockLinkRequestRouter struct {
	BaseRouter
	moduleStore    moduleStore.Module
	interfaceStore ifStore.APIInterface
	mockHandler    mock.Mock
}

func NewMockLinkRequestRouter(moduleStore moduleStore.Module, interfaceStore ifStore.APIInterface, mockHandler mock.Mock) *MockLinkRequestRouter {
	return &MockLinkRequestRouter{
		moduleStore:    moduleStore,
		interfaceStore: interfaceStore,
		mockHandler:    mockHandler,
	}
}

func (h *MockLinkRequestRouter) Handle(ctx IContext) {
	msg := ctx.GetRequest()
	httpMsg, ok := msg.(*message.HttpMessage)
	if !ok || httpMsg.Request == nil {
		ctx.SetResponse(&message.HttpMessage{
			Body:       []byte(`{"error": "Not an HTTP message"}`),
			StatusCode: http.StatusBadRequest,
			Headers:    map[string]string{"Content-Type": "application/json"},
		})
		return
	}

	req := httpMsg.Request
	// 解析 Mock 请求路径: /:module_id/:interface_id/:mock_rule_id/*path 或 /:module_id/:interface_id/*path
	path := strings.Trim(req.URL.Path, "/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 {
		ctx.SetResponse(&message.HttpMessage{
			Body:       []byte(`{"error": "Invalid Path Format, expected /:module_id/:interface_id/*path"}`),
			StatusCode: http.StatusBadRequest,
			Headers:    map[string]string{"Content-Type": "application/json"},
		})
		return
	}

	moduleIdStr := parts[0]
	interfaceIdStr := parts[1]
	mockRuleId := ""

	// 判断是否包含 mock_rule_id
	// 规则：如果 parts[2] 存在，且 parts[2] 是纯数字，则认为是 mock_rule_id
	if len(parts) >= 3 {
		if _, err := strconv.Atoi(parts[2]); err == nil {
			mockRuleId = parts[2]
		}
	}

	interfaceId, _ := strconv.ParseUint(interfaceIdStr, 10, 64)
	iface, err := h.interfaceStore.Query(context.Background(), interfaceId)
	if err != nil || iface == nil {
		ctx.SetResponse(&message.HttpMessage{
			Body:       []byte(`{"error": "Interface not found"}`),
			StatusCode: http.StatusNotFound,
			Headers:    map[string]string{"Content-Type": "application/json"},
		})
		return
	}

	moduleId, _ := strconv.ParseUint(moduleIdStr, 10, 64)
	module, err := h.moduleStore.Query(context.Background(), moduleId)
	if err != nil || module == nil {
		ctx.SetResponse(&message.HttpMessage{
			Body:       []byte(`{"error": "Module not found"}`),
			StatusCode: http.StatusNotFound,
			Headers:    map[string]string{"Content-Type": "application/json"},
		})
		return
	}

	// 构建 Mock 请求
	mockReq := types.MockRuleReq{
		MockRuleID:   mockRuleId,
		Url:          iface.URL, // 使用接口定义的原始 URL 进行匹配
		Query:        req.URL.RawQuery,
		Req:          string(msg.GetData()),
		Headers:      make(map[string]interface{}),
		ProtocolType: "http",
	}

	// 填充 Headers
	for k, v := range req.Header {
		if len(v) > 0 {
			mockReq.Headers[k] = v[0]
		}
	}

	// 注入必要的被调信息，以便 context-initor 正确解析
	mockReq.Headers["Req-Once-Callee"] = module.ServiceName

	resp, err := h.mockHandler.Mock(mockReq)
	if err != nil {
		ctx.SetResponse(&message.HttpMessage{
			Body:       []byte(`{"error": "` + err.Error() + `"}`),
			StatusCode: http.StatusInternalServerError,
			Headers:    map[string]string{"Content-Type": "application/json"},
		})
		return
	}

	// 自动生成对应协议的响应对象
	respMsg := msg.NewResponse()
	var body []byte
	if s, ok := resp.Resp.(string); ok {
		body = []byte(s)
	} else {
		body, _ = json.Marshal(resp.Resp)
	}
	respMsg.SetData(body)

	// 填充 http 特定字段
	if httpResp, ok := respMsg.(*message.HttpMessage); ok {
		httpResp.StatusCode = int(resp.Status)
		if httpResp.StatusCode == 0 {
			httpResp.StatusCode = http.StatusOK
		}
		httpResp.Headers = resp.Headers
	}

	ctx.SetResponse(respMsg)
}
