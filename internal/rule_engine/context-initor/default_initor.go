package contextinitor

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	ifStore "github.com/shuaibizhang/mockserver/internal/interface/store"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	moduleStore "github.com/shuaibizhang/mockserver/internal/module/store"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

type defaultRuleEngineContextInitor struct {
	moduleStore    moduleStore.Module
	interfaceStore ifStore.APIInterface
}

func NewDefaultRuleEngineContextInitor(moduleStore moduleStore.Module, interfaceStore ifStore.APIInterface) RuleEngineContextInitor {
	return &defaultRuleEngineContextInitor{
		moduleStore:    moduleStore,
		interfaceStore: interfaceStore,
	}
}

// Init 填充上下文信息
func (d *defaultRuleEngineContextInitor) Init(ctx context.Context, req types.MockRuleReq) (*RuleEngineContext, error) {
	ruleEngineCtx := new(RuleEngineContext)
	ruleEngineCtx.Request = make(map[string]interface{})
	var body interface{}
	var query interface{}

	// 处理mockID
	if req.MockRuleID != "" {
		mockRuleID, err := strconv.Atoi(req.MockRuleID)
		if err != nil {
			return nil, fmt.Errorf("failed to parse mock rule id: %w", err)
		}
		ruleEngineCtx.MockID = mockRuleID
	}

	// 处理url
	ruleEngineCtx.URL = req.Url
	ruleEngineCtx.Request["url"] = req.Url
	ruleEngineCtx.ExtraData = req.ExtraData

	// 获取模块id、服务名
	if req.ProtocolType == "http" {
		// 如果是http协议的话，需要根据url解析得到moduleID 和 服务名
		cond := store.NewCond().Where("url", req.Url)
		ifModels, err := d.interfaceStore.QueryByCond(ctx, cond)
		if err != nil {
			return nil, fmt.Errorf("failed to query interface by cond: %w", err)
		}

		// 获取 Callee 信息，即被调服务的usn
		CalleeUsn, ok := req.Headers["Req-Once-Callee"].(string)
		if !ok || CalleeUsn == "" {
			return nil, fmt.Errorf("Req-Once-Callee header is required for http protocol")
		}

		for _, ifModel := range ifModels {
			moduleID := ifModel.ModuleID
			moduleModel, err := d.moduleStore.Query(ctx, uint64(moduleID))
			if err != nil {
				return nil, fmt.Errorf("failed to query module by id: %w", err)
			}
			if moduleModel.ServiceName == CalleeUsn {
				ruleEngineCtx.ModuleID = int(moduleID)
				ruleEngineCtx.ServiceName = moduleModel.Name
			}
		}

		if req.Query != "" {
			// 1. 尝试解析为 JSON
			decoder := json.NewDecoder(strings.NewReader(req.Query))
			decoder.UseNumber()
			if err := decoder.Decode(&query); err != nil {
				// 2. 如果 JSON 解析失败，尝试解析为 URL Query String
				if values, err := url.ParseQuery(req.Query); err == nil {
					queryMap := make(map[string]interface{})
					for k, v := range values {
						if len(v) == 1 {
							queryMap[k] = v[0]
						} else {
							queryMap[k] = v
						}
					}
					query = queryMap
				} else {
					return nil, fmt.Errorf("query unmarshal error: %v", err)
				}
			}
		}
		ruleEngineCtx.Request["query"] = query
	}

	ruleEngineCtx.Request["header"] = req.Headers
	if req.Req != "" {
		decoder := json.NewDecoder(strings.NewReader(req.Req))
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			// 如果 Body 不是 JSON，原样保存
			body = req.Req
		}
	}

	ruleEngineCtx.Request["body"] = body
	return ruleEngineCtx, nil
}
