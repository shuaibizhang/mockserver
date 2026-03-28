package excutor

import (
	"context"
	"fmt"
	"time"

	"github.com/shuaibizhang/mockserver/internal/mock/types"
	resp_rule_store "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	contextinitor "github.com/shuaibizhang/mockserver/internal/rule_engine/context-initor"
	respgenerator "github.com/shuaibizhang/mockserver/internal/rule_engine/resp-generator"
	resptemplateloader "github.com/shuaibizhang/mockserver/internal/rule_engine/resp-template-loader"
	rulematcher "github.com/shuaibizhang/mockserver/internal/rule_engine/rule-matcher"
	ruleprovider "github.com/shuaibizhang/mockserver/internal/rule_engine/rule-provider"
	"github.com/shuaibizhang/mockserver/log"
)

const (
	TagExcutor = "_rule_engine_excutor"
)

type RuleExecutor interface {
	Execute(ctx context.Context, req types.MockRuleReq) (*types.MockRuleResp, error)
	SetRuleContextInitor(contextInitor contextinitor.RuleEngineContextInitor) RuleExecutor
	SetRuleProvider(ruleProvider ruleprovider.RuleProvider) RuleExecutor
	SetRuleMatcherChain(ruleMatcher rulematcher.RuleMatcherChain) RuleExecutor
	SetResponseTemplateLoader(responseTemplateLoader resptemplateloader.ResponseTemplateLoader) RuleExecutor
	SetResponseGenerator(responseGenerator respgenerator.ResponseGenerator) RuleExecutor
	SetNextExecutor(nextExcutor RuleExecutor) RuleExecutor
}

type ruleExecutor struct {
	contextInitor          contextinitor.RuleEngineContextInitor
	ruleProvider           ruleprovider.RuleProvider
	ruleMatcherChain       rulematcher.RuleMatcherChain
	responseTemplateLoader resptemplateloader.ResponseTemplateLoader
	responseGenerator      respgenerator.ResponseGenerator
	nextExecutor           RuleExecutor
}

func NewRuleExecutor(
	contextInitor contextinitor.RuleEngineContextInitor,
	ruleProvider ruleprovider.RuleProvider,
	ruleMatcherChain rulematcher.RuleMatcherChain,
	responseTemplateLoader resptemplateloader.ResponseTemplateLoader,
	responseGenerator respgenerator.ResponseGenerator,
) RuleExecutor {
	return &ruleExecutor{
		contextInitor:          contextInitor,
		ruleProvider:           ruleProvider,
		ruleMatcherChain:       ruleMatcherChain,
		responseTemplateLoader: responseTemplateLoader,
		responseGenerator:      responseGenerator,
	}
}

func (e *ruleExecutor) SetRuleContextInitor(contextInitor contextinitor.RuleEngineContextInitor) RuleExecutor {
	e.contextInitor = contextInitor
	return e
}

func (e *ruleExecutor) SetRuleProvider(ruleProvider ruleprovider.RuleProvider) RuleExecutor {
	e.ruleProvider = ruleProvider
	return e
}

func (e *ruleExecutor) SetRuleMatcherChain(ruleMatcher rulematcher.RuleMatcherChain) RuleExecutor {
	e.ruleMatcherChain = ruleMatcher
	return e
}

func (e *ruleExecutor) SetResponseTemplateLoader(responseTemplateLoader resptemplateloader.ResponseTemplateLoader) RuleExecutor {
	e.responseTemplateLoader = responseTemplateLoader
	return e
}

func (e *ruleExecutor) SetResponseGenerator(responseGenerator respgenerator.ResponseGenerator) RuleExecutor {
	e.responseGenerator = responseGenerator
	return e
}

func (e *ruleExecutor) SetNextExecutor(nextExcutor RuleExecutor) RuleExecutor {
	e.nextExecutor = nextExcutor
	return e
}

func (e *ruleExecutor) getResponseRuleAndResponseTemplate(ctx context.Context, ruleEngineCtx *contextinitor.RuleEngineContext) (*resp_rule_store.RespRuleModel, interface{}, error) {
	// 获取规则列表，这个规则必须可以获取RuleDetailModel，后续使用这个进行规则匹配
	rules, err := e.ruleProvider.GetRules(ctx, ruleEngineCtx)
	if err != nil {
		return nil, nil, fmt.Errorf("get rules failed: %w", err)
	}
	log.ZLog.Infof(ctx, TagExcutor, "until get rules success, cost time %v", time.Since(ruleEngineCtx.StartTime).Milliseconds())

	// 获取匹配的规则
	matchedRule := e.ruleMatcherChain.MatchRule(ctx, rules, ruleEngineCtx)
	if matchedRule == nil {
		return nil, nil, nil
	}
	log.ZLog.Infof(ctx, TagExcutor, "until matched rule success, cost time %v, matched rule : %+v", time.Since(ruleEngineCtx.StartTime).Milliseconds(), matchedRule.JSONString())

	respTraceID := matchedRule.GetTraceID()
	if respTraceID != "" {
		log.ZLog.Infof(ctx, TagExcutor, "matched rule has resp trace id: %v", respTraceID)
		ruleEngineCtx.RespTraceID = respTraceID
	}

	// 优先从数据库中加载响应规则和响应模板数据
	respRule, respTemplateData, err := e.responseTemplateLoader.LoadRespRuleAndRespTemplate(ctx, matchedRule)
	if err != nil {
		return nil, nil, fmt.Errorf("load response rule and response template failed: %w", err)
	}
	// 当是python脚本且响应模板数据为空时，还需继续加载，从流量回放数据库中加载或从redis中加载
	if respTemplateData == nil && respRule.Type == resp_rule_store.RespRuleTypePython {
		log.ZLog.Infof(ctx, TagExcutor, "resp rule is python script and respTemplateData nil, load next executor respTemplateData")
		if e.nextExecutor != nil {
			if next, ok := e.nextExecutor.(*ruleExecutor); ok {
				_, respTemplateData, err = next.getResponseRuleAndResponseTemplate(ctx, ruleEngineCtx)
				if err != nil {
					return respRule, nil, fmt.Errorf("get next executor respRule failed: %w", err)
				}
			}
		}
	}

	return respRule, respTemplateData, nil
}

func (e *ruleExecutor) Execute(ctx context.Context, req types.MockRuleReq) (*types.MockRuleResp, error) {
	defaultResp := &types.MockRuleResp{
		Delayed: 0,
		Status:  200,
		Message: "",
		Resp:    nil,
	}

	startTime := time.Now()
	// 初始化规则执行参数
	ruleEngineCtx, err := e.contextInitor.Init(ctx, req)
	if err != nil {
		log.ZLog.Errorf(ctx, TagExcutor, "until init rule param failed: %v", err)
		return defaultResp, nil
	}
	ruleEngineCtx.StartTime = startTime
	log.ZLog.Infof(ctx, TagExcutor, "until init rule param success, cost time: %v, ruleEngineCtx: %+v", time.Since(startTime).Milliseconds(), ruleEngineCtx)

	// 获取响应规则（包含响应执行脚本）和响应模板数据
	respRule, respTemplateData, err := e.getResponseRuleAndResponseTemplate(ctx, ruleEngineCtx)
	if err != nil {
		log.ZLog.Errorf(ctx, TagExcutor, "get response rule and response template failed: %v", err)
		// return defaultResp, nil
	}
	log.ZLog.Infof(ctx, TagExcutor, "until get response rule and response template success, cost time: %v, respRule: %+v, respTemplateData: %+v", time.Since(startTime).Milliseconds(), respRule, respTemplateData)

	// 根据规则和响应模板数据生成响应
	resp, err := e.responseGenerator.GenResp(ctx, ruleEngineCtx, respRule, respTemplateData)
	if err != nil {
		log.ZLog.Errorf(ctx, TagExcutor, "generate response failed: %v", err)
		if ruleEngineCtx != nil {
			defaultResp.TraceID = ruleEngineCtx.RespTraceID
		}
		return defaultResp, nil
	}
	if resp == nil {
		if ruleEngineCtx != nil {
			defaultResp.TraceID = ruleEngineCtx.RespTraceID
		}
		return defaultResp, nil
	}
	log.ZLog.Infof(ctx, TagExcutor, "until generate response success, cost time: %v", time.Since(startTime).Milliseconds())

	return resp, nil
}
