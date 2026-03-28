package rulematcher

import (
	"reflect"
	"strings"

	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/rule"
)

const (
	RequestFieldBody    = "body"
	RequestFieldHeaders = "headers"
	RequestFieldQuery   = "query"
)

func getRequestField(ruleEngineCtx *contextinitor.RuleEngineContext, fieldType string) map[string]interface{} {
	if ruleEngineCtx.Request[fieldType] == nil {
		return nil
	}

	res, ok := ruleEngineCtx.Request[fieldType].(map[string]interface{})
	if !ok {
		return nil
	}

	return res
}

func checkDetails(val interface{}, rule *rule.KCV) bool {
	switch rule.Condition {
	case "equal":
		return reflect.DeepEqual(val, rule.Value)
	case "unequal":
		return !reflect.DeepEqual(val, rule.Value)
	case "contains":
		return contains(val, rule.Value)
	case "uncontains":
		return !contains(val, rule.Value)
	}
	return false
}

func contains(a, b interface{}) bool {
	switch arr := a.(type) {
	case []interface{}:
		for _, item := range arr {
			if item == b {
				return true
			}
		}
	case string:
		return strings.Contains(a.(string), b.(string))
	}
	return false
}
