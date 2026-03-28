package mock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/shuaibizhang/mockserver/internal/config"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	"github.com/shuaibizhang/mockserver/internal/store/redis"
)

const (
	RedisKeyMockRules   = "mock:rules"
	RedisKeyMockMapping = "mock:mapping"
)

// 临时固定响应（设置在redis中，固定返回值）
type tempStaticMock struct{}

func NewTempStaticMock() Mock {
	return &tempStaticMock{}
}

// 设置mock规则到redis中
func (m *tempStaticMock) SetMockRule(mockRule types.MockRule) error {
	if mockRule.ID == "" {
		return errors.New("mock rule id is empty")
	}

	// 序列化mock规则
	data, err := json.Marshal(mockRule)
	if err != nil {
		return fmt.Errorf("failed to marshal mock rule: %w", err)
	}

	ctx := context.Background()
	cli := redis.GetRedisCli(&config.GetConfig().RedisConfig)

	_, err = cli.HSet(ctx, RedisKeyMockRules, mockRule.ID, string(data))
	if err != nil {
		return fmt.Errorf("failed to save mock rule to redis: %w", err)
	}

	// 如果包含 module_id, interface_id, path，则建立映射
	// module_id -> Callee
	// interface_id -> CallerPath
	// path -> TracePath
	if mockRule.MockRuleCondition.Callee != "" && mockRule.CallerPath != "" {
		mappingKey := fmt.Sprintf("%s:%s:%s", mockRule.MockRuleCondition.Callee, mockRule.CallerPath, mockRule.TracePath)
		_, err = cli.HSet(ctx, RedisKeyMockMapping, mappingKey, mockRule.ID)
		if err != nil {
			return fmt.Errorf("failed to save mock mapping to redis: %w", err)
		}
	}

	return nil
}

func (m *tempStaticMock) GetMockRuleID(moduleID, interfaceID, path string) (string, error) {
	ctx := context.Background()
	cli := redis.GetRedisCli(&config.GetConfig().RedisConfig)

	mappingKey := fmt.Sprintf("%s:%s:%s", moduleID, interfaceID, path)
	val, err := cli.HGet(ctx, RedisKeyMockMapping, mappingKey)
	if err != nil {
		return "", fmt.Errorf("failed to get mock rule id from redis: %w", err)
	}
	return val, nil
}

func (m *tempStaticMock) PreMock(ctx context.Context, req types.MockRuleReq) error {
	return nil
}

// 从redis中加载mock规则，返回固定响应
func (m *tempStaticMock) Mock(req types.MockRuleReq) (types.MockRuleResp, error) {
	if req.MockRuleID == "" {
		return types.MockRuleResp{}, errors.New("mock rule id is required in request")
	}

	ctx := context.Background()
	cli := redis.GetRedisCli(&config.GetConfig().RedisConfig)

	// 从redis中检索规则
	val, err := cli.HGet(ctx, RedisKeyMockRules, req.MockRuleID)
	if err != nil {
		return types.MockRuleResp{}, fmt.Errorf("failed to get mock rule from redis: %w", err)
	}
	if val == "" {
		return types.MockRuleResp{}, errors.New("mock rule not found")
	}

	var rule types.MockRule
	if err := json.Unmarshal([]byte(val), &rule); err != nil {
		return types.MockRuleResp{}, fmt.Errorf("failed to unmarshal mock rule: %w", err)
	}

	if rule.Status == 2 {
		return types.MockRuleResp{}, errors.New("mock rule is deleted")
	}

	resp := types.MockRuleResp{
		Delayed: rule.Delayed,
		Status:  rule.StatusCode,
		Resp:    rule.Resp,
		TraceID: rule.TraceID,
		Headers: rule.RespHeaders,
	}

	return resp, nil
}

func (m *tempStaticMock) PostMock(req types.MockRuleReq) error {
	return nil
}
