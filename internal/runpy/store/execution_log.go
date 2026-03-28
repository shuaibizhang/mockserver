package store

import (
	"context"

	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

// ExecutionLog 定义脚本执行日志的操作接口
type ExecutionLog interface {
	Save(ctx context.Context, model *ExecutionLogModel) error
	GetByExecutionID(ctx context.Context, executionID string) (*ExecutionLogModel, error)
}

type executionLogImpl struct {
	s *store.Store
}

// NewExecutionLog 创建 ExecutionLog 实例
func NewExecutionLog(s *store.Store) ExecutionLog {
	return &executionLogImpl{s: s}
}

// Save 实现保存执行日志
func (m *executionLogImpl) Save(ctx context.Context, model *ExecutionLogModel) error {
	id, err := m.s.SaveRecord(ctx, model.TableName(), model.ID, model)
	if err != nil {
		return err
	}
	model.ID = id
	return nil
}

// GetByExecutionID 根据 execution_id 查询执行日志
func (m *executionLogImpl) GetByExecutionID(ctx context.Context, executionID string) (*ExecutionLogModel, error) {
	var models []*ExecutionLogModel
	cond := store.NewCond().Where("execution_id", executionID)
	err := m.s.Query(ctx, (&ExecutionLogModel{}).TableName(), cond, nil, &models)
	if err != nil {
		return nil, err
	}
	if len(models) == 0 {
		return nil, store.ErrRecordNotFound
	}
	return models[0], nil
}
