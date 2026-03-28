package mock

import (
	"context"
	"encoding/json"

	"github.com/shuaibizhang/mockserver/internal/mock/types"
	"github.com/shuaibizhang/mockserver/internal/rule_engine/excutor"
	"github.com/shuaibizhang/mockserver/log"
)

type ruleEngineMock struct {
	executor excutor.RuleExecutor
}

func NewRuleEngineMock(executor excutor.RuleExecutor) Mock {
	return &ruleEngineMock{
		executor: executor,
	}
}

func (m *ruleEngineMock) SetMockRule(mockRule types.MockRule) error {
	log.ZLog.Infof(context.Background(), "ruleEngineMock", "SetMockRule: %+v", mockRule)
	return nil
}

func (m *ruleEngineMock) PreMock(ctx context.Context, req types.MockRuleReq) error {
	log.ZLog.Infof(ctx, "ruleEngineMock", "PreMock: %+v", req)
	return nil
}

func (m *ruleEngineMock) Mock(req types.MockRuleReq) (types.MockRuleResp, error) {
	resp, err := m.executor.Execute(context.Background(), req)
	if err != nil {
		return types.MockRuleResp{}, err
	}
	if resp == nil {
		resp = &types.MockRuleResp{}
	}
	resp.Headers = make(map[string]string)
	mockRes := types.MockRes{
		Status:       types.RespMockSuccessStatus,
		MockType:     types.MockTypeRuleEngine,
		ExecScriptID: resp.ExecutionID,
	}
	jsonStr, err := json.Marshal(mockRes)
	if err != nil {
		return types.MockRuleResp{}, err
	}
	resp.Headers[types.RespMockAll] = string(jsonStr)
	return *resp, nil
}

func (m *ruleEngineMock) PostMock(req types.MockRuleReq) error {
	log.ZLog.Infof(context.Background(), "ruleEngineMock", "PostMock: %+v", req)
	return nil
}

func (m *ruleEngineMock) GetMockRuleID(moduleID, interfaceID, path string) (string, error) {
	log.ZLog.Infof(context.Background(), "ruleEngineMock", "GetMockRuleID: %s, %s, %s", moduleID, interfaceID, path)
	return "", nil
}
