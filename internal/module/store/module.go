package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// Module 定义增删改查的接口
type Module interface {
	Save(ctx context.Context, module *ModuleModel) error
	Query(ctx context.Context, id uint64) (*ModuleModel, error)
	QueryByCond(ctx context.Context, cond store.Cond) (*ModuleModel, error)
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context, cond store.Cond) ([]*ModuleModel, error)
}

type moduleImpl struct {
	s *store.Store
}

// NewModule 创建 Module 实例
func NewModule(s *store.Store) Module {
	return &moduleImpl{s: s}
}

// Save 实现保存或更新模块
func (m *moduleImpl) Save(ctx context.Context, model *ModuleModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// Query 实现根据 ID 查询模块
func (m *moduleImpl) Query(ctx context.Context, id uint64) (*ModuleModel, error) {
	var model ModuleModel
	err := m.s.QueryByID(ctx, model.TableName(), id, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (m *moduleImpl) QueryByCond(ctx context.Context, cond store.Cond) (*ModuleModel, error) {
	var model ModuleModel
	err := m.s.Query(ctx, model.TableName(), cond, nil, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

// Delete 实现根据 ID 删除模块
func (m *moduleImpl) Delete(ctx context.Context, id uint64) error {
	model := &ModuleModel{}
	return m.s.DeleteByID(ctx, model.TableName(), id)
}

// List 实现根据条件查询模块列表
func (m *moduleImpl) List(ctx context.Context, cond store.Cond) ([]*ModuleModel, error) {
	var list []*ModuleModel
	model := &ModuleModel{}
	err := m.s.Query(ctx, model.TableName(), cond, nil, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
