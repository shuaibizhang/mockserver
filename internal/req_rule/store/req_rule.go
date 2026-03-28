package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// ReqRule 定义增删改查的接口
type ReqRule interface {
	Save(ctx context.Context, model *ReqRuleModel) error
	Query(ctx context.Context, id uint64) (*ReqRuleModel, error)
	QueryByCond(ctx context.Context, cond store.Cond) ([]*ReqRuleModel, error)
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context, cond store.Cond) ([]*ReqRuleModel, error)
}

type reqRuleImpl struct {
	s *store.Store
}

// NewReqRule 创建 ReqRule 实例
func NewReqRule(s *store.Store) ReqRule {
	return &reqRuleImpl{s: s}
}

// Save 实现保存或更新规则
func (m *reqRuleImpl) Save(ctx context.Context, model *ReqRuleModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// Query 实现根据 ID 查询规则
func (m *reqRuleImpl) Query(ctx context.Context, id uint64) (*ReqRuleModel, error) {
	var model ReqRuleModel
	err := m.s.QueryByID(ctx, model.TableName(), id, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (m *reqRuleImpl) QueryByCond(ctx context.Context, cond store.Cond) ([]*ReqRuleModel, error) {
	var models []*ReqRuleModel
	err := m.s.Query(ctx, (&ReqRuleModel{}).TableName(), cond, nil, &models)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, store.ErrRecordNotFound
	}
	return models, nil
}

// Delete 实现根据 ID 删除规则
func (m *reqRuleImpl) Delete(ctx context.Context, id uint64) error {
	model := &ReqRuleModel{}
	return m.s.DeleteByID(ctx, model.TableName(), id)
}

// List 实现根据条件查询规则列表
func (m *reqRuleImpl) List(ctx context.Context, cond store.Cond) ([]*ReqRuleModel, error) {
	var list []*ReqRuleModel
	model := &ReqRuleModel{}
	err := m.s.Query(ctx, model.TableName(), cond, nil, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
