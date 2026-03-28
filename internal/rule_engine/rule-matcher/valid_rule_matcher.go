package rulematcher

import (
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type validRuleMatcher struct {
}

func (m *validRuleMatcher) Name() string {
	return "ValidRuleMatcher"
}

func (m *validRuleMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	ruleDetail := rule.GetRuleDetail()
	if ruleDetail == nil {
		return false
	}

	// 只要有一个【有效】的条件，则认为是有效规则
	// Trace 检查有效性: trace 内容不为空 且 tracePath 不为空
	if rule.GetTraceJsonPath() != "" && ruleDetail.GetTraceValue() != "" {
		return true
	}

	// Caller 检查有效性: caller 内容不为空 且 callerPath 不为空
	if rule.GetCallerJsonPath() != "" && ruleDetail.GetCallerValue() != "" {
		return true
	}

	// Body 检查有效性: 列表不为空
	if len(ruleDetail.GetBodyPatterns()) > 0 {
		return true
	}

	// Query 检查有效性: 列表不为空
	if len(ruleDetail.GetQueryPatterns()) > 0 {
		return true
	}

	// Header 检查有效性: 列表不为空
	if len(ruleDetail.GetHeaderPatterns()) > 0 {
		return true
	}

	return false
}
