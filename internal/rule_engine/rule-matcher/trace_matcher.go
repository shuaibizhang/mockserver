package rulematcher

import (
	"github.com/oliveagle/jsonpath"
	"github.com/spf13/cast"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type traceMatcher struct {
}

func (m *traceMatcher) Name() string {
	return "TraceMatcher"
}

func (m *traceMatcher) Match(rule rule.Rule, ruleParam *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	traceJSONPath := rule.GetTraceJsonPath()
	trace := ruleDetail.GetTraceValue()

	// 有一个不为空，就不匹配
	if traceJSONPath != "" && trace != "" {
		// 两个均不空，根据traceJsonPath进行匹配
		body := getRequestField(ruleParam, RequestFieldBody)
		if body == nil {
			return false
		}

		val, err := jsonpath.JsonPathLookup(body, traceJSONPath)
		if err != nil {
			return false
		}
		v := cast.ToString(val)
		if v != trace {
			return false
		}
		// if !contains(v, trace) {
		// 	return false
		// }
	}

	return true
}
