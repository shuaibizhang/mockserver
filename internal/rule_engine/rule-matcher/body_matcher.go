package rulematcher

import (
	"github.com/oliveagle/jsonpath"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type bodyConditionMatcher struct {
}

func (m *bodyConditionMatcher) Name() string {
	return "BodyConditionMatcher"
}

func (m *bodyConditionMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	bodyConditionList, body := ruleDetail.GetBodyPatterns(), getRequestField(ruleEngineCtx, RequestFieldBody)
	if len(bodyConditionList) == 0 || body == nil {
		return true
	}

	for _, cond := range bodyConditionList {
		val, err := jsonpath.JsonPathLookup(body, cond.Key)
		if err != nil {
			return false
		}
		if !checkDetails(val, cond) {
			return false
		}
	}

	return true
}
