package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// RespRule 定义增删改查的接口
type RespRule interface {
	Save(ctx context.Context, model *RespRuleModel) error
	Query(ctx context.Context, id uint64) (*RespRuleModel, error)
	QueryByCond(ctx context.Context, cond store.Cond) (*RespRuleModel, error)
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context, cond store.Cond) ([]*RespRuleModel, error)
}

type respRuleImpl struct {
	s *store.Store
}

// NewRespRule 创建 RespRule 实例
func NewRespRule(s *store.Store) RespRule {
	return &respRuleImpl{s: s}
}

// Save 实现保存或更新规则
func (m *respRuleImpl) Save(ctx context.Context, model *RespRuleModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// Query 实现根据 ID 查询规则
func (m *respRuleImpl) Query(ctx context.Context, id uint64) (*RespRuleModel, error) {
	var model RespRuleModel
	err := m.s.QueryByID(ctx, model.TableName(), id, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (m *respRuleImpl) QueryByCond(ctx context.Context, cond store.Cond) (*RespRuleModel, error) {
	var model RespRuleModel
	err := m.s.Query(ctx, model.TableName(), cond, nil, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

// Delete 实现根据 ID 删除规则
func (m *respRuleImpl) Delete(ctx context.Context, id uint64) error {
	model := &RespRuleModel{}
	return m.s.DeleteByID(ctx, model.TableName(), id)
}

// List 实现根据条件查询规则列表
func (m *respRuleImpl) List(ctx context.Context, cond store.Cond) ([]*RespRuleModel, error) {
	var list []*RespRuleModel
	model := &RespRuleModel{}
	err := m.s.Query(ctx, model.TableName(), cond, nil, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
