package types

type MockRule struct {
	ID                string            `json:"id"`
	MockRuleCondition MockRuleCondition `json:"mock_rule_condition"`
	TraceID           string            `json:"traceId"`
	Resp              string            `json:"resp"`
	RespType          int               `json:"resp_type"`
	StatusCode        int               `json:"status_code"`
	Cache             int               `json:"cache"`
	Delayed           int               `json:"delayed"`
	Status            int32             `json:"status"`
	TracePath         string            `json:"trace_path"`
	CallerPath        string            `json:"caller_path"`
	RespHeaders       map[string]string `json:"resp_headers"`
}

// mock规则匹配条件
type MockRuleCondition struct {
	Trace  string `json:"trace"`  // 要匹配的trace_id
	Callee string `json:"callee"` // 要匹配的callee
	Body   []*KCV `json:"params_patterns"`
	Query  []*KCV `json:"query_patterns"`
	Header []*KCV `json:"headers_patterns"`
}

// 条件
type KCV struct {
	Key       string      `json:"key"`
	Condition string      `json:"compare"`
	Value     interface{} `json:"value"`
}

type MockRuleReq struct {
	ChibiID      string                 `json:"id"` // 赤壁ID
	Headers      map[string]interface{} `json:"headers"`
	Url          string                 `json:"url"`
	Trace        string                 `json:"trace"`
	Req          string                 `json:"req"`
	Query        string                 `json:"query"`
	Callee       string                 `json:"callee"`
	CalleeFunc   string                 `json:"callee_func"`
	ProtocolType string                 `json:"protocol_type"`
	MockRuleID   string                 `json:"mock_rule_id"`
	ExtraData    string                 `json:"extra_data"`
	Source       string                 `json:"source"`
}

type MockRuleResp struct {
	Delayed     int               `json:"delayed"`
	Status      int               `json:"status"`
	Message     string            `json:"message"`
	Resp        interface{}       `json:"resp"`
	TraceID     string            `json:"trace_id"`
	Headers     map[string]string `json:"resp_headers"`
	ExecutionID string            `json:"execution_id"`
}

const (
	MockTypeStatic     = "static"      // 固定响应类型
	MockTypeRuleEngine = "rule_engine" // 规则引擎响应类型

	ReqMockAll  = "Req-All-Mock"  // 请求时mock头，标识mock流量，做mock控制
	RespMockAll = "Resp-All-Mock" // 响应时mock头，返回mock信息

	RespMockSuccessStatus = "mock success" // 响应时mock头，返回mock成功信息
	RespMockFailedStatus  = "mock failed"  // 响应时mock头，返回mock成功信息
)

// 标识mock流量
type MockPoint struct {
	Callee     string `json:"callee"` // 转发mock使用
	CalleeFunc string `json:"callee_func"`
	RunMockID  string `json:"run_mock_id"`
	MockType   string `json:"mock_type"`
}

type MockRes struct {
	Status       string `json:"status"`
	MockType     string `json:"mock_type"`
	ExecScriptID string `json:"exec_script_id"`
}
