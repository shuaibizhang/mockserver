package rulematcher

import (
	"github.com/oliveagle/jsonpath"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type queryConditionMatcher struct {
}

func (m *queryConditionMatcher) Name() string {
	return "QueryConditionMatcher"
}

func (m *queryConditionMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	queryConditionList, query := ruleDetail.GetQueryPatterns(), getRequestField(ruleEngineCtx, RequestFieldQuery)
	if len(queryConditionList) == 0 || query == nil {
		return true
	}

	for _, cond := range queryConditionList {
		val, err := jsonpath.JsonPathLookup(query, cond.Key)
		if err != nil {
			return false
		}
		if !checkDetails(val, cond) {
			return false
		}
	}

	return true
}
