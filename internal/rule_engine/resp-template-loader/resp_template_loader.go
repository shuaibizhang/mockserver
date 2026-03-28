package resptemplateloader

import (
	"context"

	respRuleStore "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type ResponseTemplateLoader interface {
	LoadRespRuleAndRespTemplate(ctx context.Context, matchedRule rule.Rule) (*respRuleStore.RespRuleModel, interface{}, error)
}
