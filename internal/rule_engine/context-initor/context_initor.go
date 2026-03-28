package contextinitor

import (
	"context"
	"time"

	"github.com/shuaibizhang/mockserver/internal/mock/types"
)

type RuleEngineContextInitor interface {
	Init(ctx context.Context, req types.MockRuleReq) (*RuleEngineContext, error)
}

type RuleEngineContext struct {
	ModuleID    int                    // 模块id
	ServiceName string                 // 服务名称
	URL         string                 // 方法
	MockID      int                    // mock 规则id
	ExtraData   string                 // 额外数据
	Request     map[string]interface{} // 请求数据
	TraceID     string                 // trace id
	RespTraceID string                 // 最终响应的 trace id
	Caller      string                 // 调用方
	StartTime   time.Time              // 开始时间
}
