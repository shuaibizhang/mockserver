package rule

type Rule interface {
	GetRuleName() string
	GetRuleID() int
	GetRuleDetail() *RuleDetail
	GetTraceJsonPath() string
	GetCallerJsonPath() string
	GetRespInfo() RespInfo
	GetTraceID() string
	JSONString() string
}

type RespInfo struct {
	// 普通规则响应数据
	RespID     int
	TemplateID int
}

type RuleDetail struct {
	Trace  interface{} `json:"trace"`
	Caller interface{} `json:"caller"`
	Body   []*KCV      `json:"body"`
	Query  []*KCV      `json:"query"`
	Header []*KCV      `json:"headers"`
}

func (rd *RuleDetail) GetTraceValue() string {
	return getConditionValue(rd.Trace)
}

func (rd *RuleDetail) GetCallerValue() string {
	return getConditionValue(rd.Caller)
}

func (rd *RuleDetail) GetBodyPatterns() []*KCV {
	return rd.Body
}

func (rd *RuleDetail) GetHeaderPatterns() []*KCV {
	return rd.Header
}

func (rd *RuleDetail) GetQueryPatterns() []*KCV {
	return rd.Query
}

func getConditionValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case map[string]interface{}:
		if matchVal, ok := val["match_value"]; ok {
			if s, ok := matchVal.(string); ok {
				return s
			}
		}
	}
	return ""
}

type KCV struct {
	Key       string `json:"key"`
	Condition string `json:"condition"`
	Value     string `json:"value"`
}
