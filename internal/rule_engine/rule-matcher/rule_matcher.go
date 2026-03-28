package rulematcher

import (
	"strings"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

var (
	DefaultMatcher = NewOrRuleMatcher(
		&mockIDMatcher{},
		NewAndRuleMatcher(
			&validRuleMatcher{}, &traceMatcher{}, &callerMatcher{}, &headerConditionMatcher{}, &queryConditionMatcher{}, &bodyConditionMatcher{},
		),
	)
)

type RuleMatcher interface {
	Name() string
	Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool
}

type andRuleMatcher struct {
	matchers []RuleMatcher
}

func NewAndRuleMatcher(matchers ...RuleMatcher) RuleMatcher {
	return &andRuleMatcher{
		matchers: matchers,
	}
}

func (a *andRuleMatcher) Name() string {
	matcherNames := make([]string, 0, len(a.matchers))
	for _, matcher := range a.matchers {
		matcherNames = append(matcherNames, matcher.Name())
	}
	return "and(" + strings.Join(matcherNames, ",") + ")"
}

func (a *andRuleMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	// 有一个失败即失败
	for _, matcher := range a.matchers {
		if !matcher.Match(rule, ruleEngineCtx) {
			return false
		}
	}
	return true
}

type orRuleMatcher struct {
	matchers []RuleMatcher
}

func NewOrRuleMatcher(matchers ...RuleMatcher) RuleMatcher {
	return &orRuleMatcher{
		matchers: matchers,
	}
}

func (o *orRuleMatcher) Name() string {
	matcherNames := make([]string, 0, len(o.matchers))
	for _, matcher := range o.matchers {
		matcherNames = append(matcherNames, matcher.Name())
	}
	return "or(" + strings.Join(matcherNames, ",") + ")"
}

func (o *orRuleMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	// 有一个成功即成功
	for _, matcher := range o.matchers {
		if matcher.Match(rule, ruleEngineCtx) {
			return true
		}
	}
	return false
}

type notRuleMatcher struct {
	matcher RuleMatcher
}

func NewNotRuleMatcher(matcher RuleMatcher) RuleMatcher {
	return &notRuleMatcher{
		matcher: matcher,
	}
}

func (n *notRuleMatcher) Name() string {
	return "not(" + n.matcher.Name() + ")"
}

func (n *notRuleMatcher) Match(rule rule.Rule, ruleEngineCtx *contextinitor.RuleEngineContext) bool {
	return !n.matcher.Match(rule, ruleEngineCtx)
}
