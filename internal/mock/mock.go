package mock

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/mock/types"
)

type Mock interface {
	// 设置mock规则
	SetMockRule(mockRule types.MockRule) error

	// 在mock之前做处理，例如对解析得到的请求进行序列化、反序列化、字段解析(字段为pb、字段为范型、字段为jsonPath、为数据模板等)
	PreMock(ctx context.Context, req types.MockRuleReq) error

	// 进行mock
	Mock(req types.MockRuleReq) (types.MockRuleResp, error)

	// 在mock之后做处理，例如对mock响应做保存，将mock响应序列化等
	PostMock(req types.MockRuleReq) error

	// GetMockRuleID 根据模块id、接口id、path 获取mock规则id
	GetMockRuleID(moduleID, interfaceID, path string) (string, error)
}
