package resptemplateloader

import (
	"context"
	"encoding/json"
	"strings"

	dataTemplateStore "github.com/shuaibizhang/mockserver/internal/data_template/store"
	respRuleStore "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

type defaultResponseTemplateLoader struct {
	respRuleStore     respRuleStore.RespRule
	dataTemplateStore dataTemplateStore.DataTemplate
}

func NewDefaultResponseTemplateLoader(
	respRuleStore respRuleStore.RespRule,
	dataTemplateStore dataTemplateStore.DataTemplate,
) ResponseTemplateLoader {
	return &defaultResponseTemplateLoader{
		respRuleStore:     respRuleStore,
		dataTemplateStore: dataTemplateStore,
	}
}

func (l *defaultResponseTemplateLoader) LoadRespRuleAndRespTemplate(ctx context.Context, matchedRule rule.Rule) (*respRuleStore.RespRuleModel, interface{}, error) {
	respInfo := matchedRule.GetRespInfo()

	respRule, err := l.respRuleStore.Query(ctx, uint64(respInfo.RespID))
	if err != nil {
		return nil, nil, err
	}

	if respRule == nil || respRule.Type != respRuleStore.RespRuleTypePython {
		return respRule, nil, nil
	}

	dataTemplate, err := l.dataTemplateStore.Query(ctx, uint64(respInfo.TemplateID))
	if err != nil {
		return respRule, nil, err
	}

	if dataTemplate == nil || dataTemplate.Data == "" {
		return respRule, nil, nil
	}

	var respTemplateData interface{}
	decoder := json.NewDecoder(strings.NewReader(dataTemplate.Data))
	decoder.UseNumber()
	if err := decoder.Decode(&respTemplateData); err != nil {
		return respRule, nil, err
	}

	return respRule, respTemplateData, nil
}
