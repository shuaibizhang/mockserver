package router

import (
	"encoding/json"
	"net/http"

	"github.com/shuaibizhang/mockserver/internal/mock"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	"github.com/shuaibizhang/mockserver/internal/server/message"
)

// MockRequestRouter 处理 Mock 业务请求
type MockRequestRouter struct {
	BaseRouter
	staticMock     mock.Mock
	ruleEngineMock mock.Mock
}

func NewMockRequestRouter(staticMock mock.Mock, ruleEngineMock mock.Mock) *MockRequestRouter {
	return &MockRequestRouter{
		staticMock:     staticMock,
		ruleEngineMock: ruleEngineMock,
	}
}

func (h *MockRequestRouter) Handle(ctx IContext) {
	msg := ctx.GetRequest()

	// 1. 从归一化 Header 中获取 MockPoint，进而获取规则 ID 和 Mock 类型
	ruleID := ""
	mockType := types.MockTypeRuleEngine // 默认走规则引擎
	if mockPointStr := msg.GetHeader()[types.ReqMockAll]; mockPointStr != "" {
		var mockPoint types.MockPoint
		if err := json.Unmarshal([]byte(mockPointStr), &mockPoint); err == nil {
			if mockPoint.RunMockID != "" {
				ruleID = mockPoint.RunMockID
			}
			mockType = mockPoint.MockType
		}
	}

	// 通过归一化上下文构建 Mock 请求
	mockReq := types.MockRuleReq{
		MockRuleID:   ruleID,
		Url:          msg.GetUrl(),
		Query:        msg.GetQuery(),
		Req:          string(msg.GetData()),
		Headers:      make(map[string]interface{}),
		ProtocolType: "http", // 标识 http 协议，以便 context-initor 解析 moduleID 和 serviceName
	}

	// 填充归一化 Header
	for k, v := range msg.GetHeader() {
		mockReq.Headers[k] = v
	}

	// 2. 根据 MockType 选择处理器
	var mockHandler mock.Mock
	if mockType == types.MockTypeStatic {
		mockHandler = h.staticMock
	} else {
		mockHandler = h.ruleEngineMock
	}

	resp, err := mockHandler.Mock(mockReq)
	if err == nil && resp.Status != 0 {
		// 自动生成对应协议的响应对象
		respMsg := msg.NewResponse()

		// 填充响应数据
		var body []byte
		if s, ok := resp.Resp.(string); ok {
			body = []byte(s)
		} else {
			body, _ = json.Marshal(resp.Resp)
		}
		respMsg.SetData(body)

		// 如果是 HTTP 响应，可以额外设置状态码和 Header
		if httpResp, ok := respMsg.(*message.HttpMessage); ok {
			httpResp.StatusCode = resp.Status
			if httpResp.Headers == nil {
				httpResp.Headers = make(map[string]string)
			}
			httpResp.Headers["Content-Type"] = "application/json"
			// 也可以从 mock 规则中透传 header
			for k, v := range resp.Headers {
				httpResp.Headers[k] = v
			}
		}

		ctx.SetResponse(respMsg)
		return
	}

	// 未匹配到规则
	respMsg := msg.NewResponse()
	respMsg.SetData([]byte(`{"error": "Mock rule not found"}`))
	if httpResp, ok := respMsg.(*message.HttpMessage); ok {
		httpResp.StatusCode = http.StatusNotFound
	}
	ctx.SetResponse(respMsg)
}
