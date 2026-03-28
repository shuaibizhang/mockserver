package rulematcher

import (
	"github.com/oliveagle/jsonpath"
	"github.com/spf13/cast"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type callerMatcher struct {
}

func (m *callerMatcher) Name() string {
	return "CallerMatcher"
}

func (m *callerMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	callerJSONPath := rule.GetCallerJsonPath()
	caller := ruleDetail.GetCallerValue()

	if callerJSONPath != "" && caller != "" {
		body := getRequestField(ruleEngineCtx, RequestFieldBody)
		if body == nil {
			return false
		}

		val, err := jsonpath.JsonPathLookup(body, callerJSONPath)
		if err != nil {
			return false
		}
		v := cast.ToString(val)
		if !contains(v, caller) {
			return false
		}
	}

	return true
}
