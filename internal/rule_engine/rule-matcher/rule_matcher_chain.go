package rulematcher

import (
	"context"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

// RuleMatcherChain 规则匹配链
type RuleMatcherChain interface {
	MatchRule(ctx context.Context, rules []rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) rule.Rule
}

type ruleMatcherChain struct {
	ruleMatchers []RuleMatcher
}

func NewRuleMatcherChain(ruleMatchers ...RuleMatcher) RuleMatcherChain {
	return &ruleMatcherChain{ruleMatchers: ruleMatchers}
}

func (m *ruleMatcherChain) MatchRule(ctx context.Context, rules []rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) rule.Rule {
	for _, matcher := range m.ruleMatchers {
		for _, rule := range rules {
			if matcher.Match(rule, ruleEngineCtx) {
				return rule
			}
		}
	}
	return nil
}
