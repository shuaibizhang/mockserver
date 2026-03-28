package rulematcher

import (
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type mockIDMatcher struct {
}

func (m *mockIDMatcher) Name() string {
	return "MockIDMatcher"
}

func (m *mockIDMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	return rule.GetRuleID() == ruleEngineCtx.MockID
}
