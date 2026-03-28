package rulematcher

import (
	"github.com/oliveagle/jsonpath"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type headerConditionMatcher struct {
}

func (m *headerConditionMatcher) Name() string {
	return "HeaderConditionMatcher"
}

func (m *headerConditionMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	headerList, headers := ruleDetail.GetHeaderPatterns(), getRequestField(ruleEngineCtx, RequestFieldHeaders)
	if len(headerList) == 0 || headers == nil {
		return true
	}

	for _, h := range headerList {
		val, err := jsonpath.JsonPathLookup(headers, h.Key)
		if err != nil {
			return false
		}
		if !checkDetails(val, h) {
			return false
		}
	}

	return true
}
