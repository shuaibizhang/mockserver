package respgenerator

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/oliveagle/jsonpath"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	respRuleStore "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	"github.com/shuaibizhang/mockserver/internal/runpy"
)

const (
	TagResponseGenerator = "ResponseGenerator"
)

type ResponseGenerator interface {
	// 根据规则内容生成响应，例如执行python脚本、shell脚本或返回json固定响应
	GenResp(ctx context.Context, ruleEngineCtx *contextinitor.RuleEngineContext, respRule *respRuleStore.RespRuleModel, respTemplate interface{}) (*types.MockRuleResp, error)
}

type defaultResponseGenerator struct {
}

func NewDefaultResponseGenerator() ResponseGenerator {
	return &defaultResponseGenerator{}
}

func (d *defaultResponseGenerator) GenResp(ctx context.Context, ruleEngineCtx *contextinitor.RuleEngineContext, respRule *respRuleStore.RespRuleModel, respTemplate interface{}) (*types.MockRuleResp, error) {
	if respRule == nil {
		return nil, nil
	}
	script := respRule.Resp
	scriptType := respRule.Type
	req := ruleEngineCtx.Request

	var (
		ret         interface{}
		executionID string
		err         error
	)

	switch scriptType {
	case respRuleStore.RespRuleTypePython:
		ret, executionID, err = runpy.Execute(ctx, script, req, respTemplate, ruleEngineCtx.ExtraData)
		if err != nil {
			return nil, fmt.Errorf("execute python script failed, err: %w", err)
		}
	case respRuleStore.RespRuleTypeJson:
		ret, err = genByParam(ctx, script, req)
		if err != nil {
			return nil, fmt.Errorf("gen json failed, err: %w", err)
		}
	}

	return &types.MockRuleResp{
		Delayed:     int(respRule.Delay),
		Status:      int(respRule.StatusCode),
		Resp:        ret,
		TraceID:     ruleEngineCtx.RespTraceID,
		ExecutionID: executionID,
	}, nil
}

// genByParam 根据请求参数生成数据
func genByParam(ctx context.Context, script string, param map[string]interface{}) (map[string]interface{}, error) {
	ret := make(map[string]interface{})
	scr := make(map[string]interface{})
	decoder := json.NewDecoder(strings.NewReader(script))
	decoder.UseNumber()
	err := decoder.Decode(&scr)
	if err != nil {
		return nil, err
	}
	for k, v := range scr {
		if v == nil {
			ret[k] = nil
			continue
		}

		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			ret[k], err = genMap(v.(map[string]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.Slice:
			ret[k], err = genList(v.([]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.String:
			val := fmt.Sprintf("%v", v)
			if strings.HasPrefix(val, "$") {
				ret[k], err = jsonpath.JsonPathLookup(param, v.(string))
				if err != nil {
					return nil, err
				}
			} else {
				ret[k] = v
			}
		default:
			ret[k] = v
		}
	}
	return ret, nil
}

func genMap(script, param map[string]interface{}) (map[string]interface{}, error) {
	ret := make(map[string]interface{})
	var err error
	for k, v := range script {
		if v == nil {
			ret[k] = nil
			continue
		}
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			ret[k], err = genMap(v.(map[string]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.Slice:
			ret[k], err = genList(v.([]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.String:
			val := fmt.Sprintf("%v", v)
			if strings.HasPrefix(val, "$") {
				ret[k], err = jsonpath.JsonPathLookup(param, val)
				if err != nil {
					return nil, err
				}
			} else {
				ret[k] = v
			}
		default:
			ret[k] = v
		}
	}
	return ret, nil
}

func genList(script []interface{}, param map[string]interface{}) ([]interface{}, error) {
	ret := make([]interface{}, 0)
	for _, v := range script {
		var tmp interface{}
		var err error

		if v == nil {
			ret = append(ret, v)
			continue
		}
		switch reflect.TypeOf(v).Kind() {
		case reflect.Map:
			tmp, err = genMap(v.(map[string]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.Slice:
			tmp, err = genList(v.([]interface{}), param)
			if err != nil {
				return nil, err
			}
		case reflect.String:
			val := fmt.Sprintf("%v", v)
			if strings.HasPrefix(val, "$") {
				tmp, err = jsonpath.JsonPathLookup(param, v.(string))
				if err != nil {
					return nil, err
				}
			} else {
				tmp = v
			}
		default:
			tmp = v
		}
		ret = append(ret, tmp)
	}
	return ret, nil
}
