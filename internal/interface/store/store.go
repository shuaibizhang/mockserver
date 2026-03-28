package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// APIInterface 定义增删改查的接口
type APIInterface interface {
	Save(ctx context.Context, model *InterfaceModel) error
	Query(ctx context.Context, id uint64) (*InterfaceModel, error)
	QueryByCond(ctx context.Context, cond store.Cond) ([]*InterfaceModel, error)
	Delete(ctx context.Context, id uint64) error
	List(ctx context.Context, cond store.Cond) ([]*InterfaceModel, error)
}

type apiInterfaceImpl struct {
	s *store.Store
}

// NewAPIInterface 创建 APIInterface 实例
func NewAPIInterface(s *store.Store) APIInterface {
	return &apiInterfaceImpl{s: s}
}

// Save 实现保存或更新接口
func (m *apiInterfaceImpl) Save(ctx context.Context, model *InterfaceModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// Query 实现根据 ID 查询接口
func (m *apiInterfaceImpl) Query(ctx context.Context, id uint64) (*InterfaceModel, error) {
	var model InterfaceModel
	err := m.s.QueryByID(ctx, model.TableName(), id, &model)
	if err != nil {
		return nil, err
	}
	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (m *apiInterfaceImpl) QueryByCond(ctx context.Context, cond store.Cond) ([]*InterfaceModel, error) {
	var models []*InterfaceModel
	err := m.s.Query(ctx, (&InterfaceModel{}).TableName(), cond, nil, &models)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, store.ErrRecordNotFound
	}
	return models, nil
}

// Delete 实现根据 ID 删除接口
func (m *apiInterfaceImpl) Delete(ctx context.Context, id uint64) error {
	model := &InterfaceModel{}
	return m.s.DeleteByID(ctx, model.TableName(), id)
}

// List 实现根据条件查询接口列表
func (m *apiInterfaceImpl) List(ctx context.Context, cond store.Cond) ([]*InterfaceModel, error) {
	var list []*InterfaceModel
	model := &InterfaceModel{}
	err := m.s.Query(ctx, model.TableName(), cond, nil, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}
