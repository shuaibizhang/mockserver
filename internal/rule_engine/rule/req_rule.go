package rule

import (
	"encoding/json"
	"fmt"

	reqruleStore "github.com/shuaibizhang/mockserver/internal/req_rule/store"
)

var _ Rule = (*ReqRule)(nil)

type ReqRule struct {
	*reqruleStore.ReqRuleModel
	TracePath  string `json:"trace_path"`
	CallerPath string `json:"caller_path"`
}

func (r *ReqRule) GetRuleName() string {
	return fmt.Sprintf("id:%d-name:%s", r.ID, r.Name)
}

func (r *ReqRule) GetRuleID() int {
	if r.ReqRuleModel == nil {
		return 0
	}
	return int(r.ID)
}

func (r *ReqRule) GetRuleDetail() *RuleDetail {
	// 直接解析
	var detail RuleDetail
	if err := json.Unmarshal([]byte(r.RuleDetails), &detail); err == nil {
		return &detail
	}

	return nil
}

func (r *ReqRule) GetTraceJsonPath() string {
	// 先从 detail 里获取，如果没有再用 r.TracePath
	detail := r.GetRuleDetail()
	if detail != nil {
		if val, ok := detail.Trace.(map[string]interface{}); ok {
			if path, ok := val["json_path"]; ok {
				if s, ok := path.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return r.TracePath
}

func (r *ReqRule) GetCallerJsonPath() string {
	detail := r.GetRuleDetail()
	if detail != nil {
		if val, ok := detail.Caller.(map[string]interface{}); ok {
			if path, ok := val["json_path"]; ok {
				if s, ok := path.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return r.CallerPath
}

func (r *ReqRule) GetRespInfo() RespInfo {
	return RespInfo{
		RespID:     int(r.RespID),
		TemplateID: int(r.TemplateID),
	}
}

func (r *ReqRule) GetTraceID() string {
	detail := r.GetRuleDetail()
	if detail == nil {
		return ""
	}
	return detail.GetTraceValue()
}

func (r *ReqRule) JSONString() string {
	b, _ := json.Marshal(r)
	return string(b)
}
