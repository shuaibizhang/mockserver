package ruleprovider

import (
	"context"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

// RuleProvider 规则提供器
type RuleProvider interface {
	GetRules(ctx context.Context, RuleEngineContext *contextinitor.RuleEngineContext) ([]rule.Rule, error)
}
