package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// DataTemplate 定义增删改查的接口
type DataTemplate interface {
	Save(ctx context.Context, model *DataTemplateModel) error
	Query(ctx context.Context, id uint64) (*DataTemplateModel, error)
	QueryByCond(ctx context.Context, cond store.Cond) (*DataTemplateModel, error)
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context, cond store.Cond) ([]*DataTemplateModel, error)
}

type dataTemplateImpl struct {
	s *store.Store
}

// NewDataTemplate 创建 DataTemplate 实例
func NewDataTemplate(s *store.Store) DataTemplate {
	return &dataTemplateImpl{s: s}
}

// Save 实现保存或更新模版
func (m *dataTemplateImpl) Save(ctx context.Context, model *DataTemplateModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// Query 实现根据 ID 查询模版
func (m *dataTemplateImpl) Query(ctx context.Context, id uint64) (*DataTemplateModel, error) {
	var model DataTemplateModel
	err := m.s.QueryByID(ctx, model.TableName(), id, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (m *dataTemplateImpl) QueryByCond(ctx context.Context, cond store.Cond) (*DataTemplateModel, error) {
	var model DataTemplateModel
	err := m.s.Query(ctx, model.TableName(), cond, nil, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

// Delete 实现根据 ID 删除模版
func (m *dataTemplateImpl) Delete(ctx context.Context, id uint64) error {
	model := &DataTemplateModel{}
	return m.s.DeleteByID(ctx, model.TableName(), id)
}

// List 实现根据条件查询模版列表
func (m *dataTemplateImpl) List(ctx context.Context, cond store.Cond) ([]*DataTemplateModel, error) {
	var list []*DataTemplateModel
	model := &DataTemplateModel{}
	err := m.s.Query(ctx, model.TableName(), cond, nil, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
