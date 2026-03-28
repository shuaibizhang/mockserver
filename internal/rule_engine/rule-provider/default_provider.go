package ruleprovider

import (
	"context"
	"fmt"

	ifStore "github.com/shuaibizhang/mockserver/internal/interface/store"
	reuRuleStore "github.com/shuaibizhang/mockserver/internal/req_rule/store"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

type defaultRuleProvider struct {
	interfaceStore ifStore.APIInterface
	reqRuleStore   reuRuleStore.ReqRule
}

func NewDefaultRuleProvider(ifStore ifStore.APIInterface, reqRuleStore reuRuleStore.ReqRule) *defaultRuleProvider {
	return &defaultRuleProvider{
		interfaceStore: ifStore,
		reqRuleStore:   reqRuleStore,
	}
}

func (d *defaultRuleProvider) GetRules(ctx context.Context, RuleEngineContext *contextinitor.RuleEngineContext) ([]rule.Rule, error) {
	moduleID, url := RuleEngineContext.ModuleID, RuleEngineContext.URL
	ifCond := store.NewCond().Where("module_id", moduleID).Where("url", url).Where("status", 0)
	ifModels, err := d.interfaceStore.QueryByCond(ctx, ifCond)
	if err != nil {
		return nil, fmt.Errorf("query interface failed, err: %w", err)
	}
	if len(ifModels) == 0 {
		return nil, fmt.Errorf("interface not found for module_id: %d, url: %s", moduleID, url)
	}
	ifModel := ifModels[0]

	reqRuleCond := store.NewCond().Where("interface_id", ifModel.ID).Where("status", 0)
	reqRuleModels, err := d.reqRuleStore.QueryByCond(ctx, reqRuleCond)
	if err != nil {
		return nil, fmt.Errorf("query req rule fialed,err: %w", err)
	}

	var rules []rule.Rule
	for _, reqRule := range reqRuleModels {
		rules = append(rules, &rule.ReqRule{
			ReqRuleModel: reqRule,
			TracePath:    ifModel.Trace,
			CallerPath:   ifModel.Caller,
		})
	}
	return rules, nil
}
