package controller

import (
	"context"

	mockserver "github.com/shuaibizhang/mockserver/idl"
	"github.com/shuaibizhang/mockserver/internal/service"
)

type MockServerController struct {
	mockserver.UnimplementedMockServerServer
	svc service.MockServerService
}

func NewMockServerController(svc service.MockServerService) *MockServerController {
	return &MockServerController{
		svc: svc,
	}
}

func (c *MockServerController) CreateModule(ctx context.Context, req *mockserver.CreateModuleRequest) (*mockserver.CreateModuleResponse, error) {
	return c.svc.CreateModule(ctx, req)
}

func (c *MockServerController) CreateInterface(ctx context.Context, req *mockserver.CreateInterfaceRequest) (*mockserver.CreateInterfaceResponse, error) {
	return c.svc.CreateInterface(ctx, req)
}

func (c *MockServerController) CreateMockRule(ctx context.Context, req *mockserver.CreateMockRuleRequest) (*mockserver.CreateMockRuleResponse, error) {
	return c.svc.CreateMockRule(ctx, req)
}

func (c *MockServerController) CreateDataTemplate(ctx context.Context, req *mockserver.CreateDataTemplateRequest) (*mockserver.CreateDataTemplateResponse, error) {
	return c.svc.CreateDataTemplate(ctx, req)
}

func (c *MockServerController) ListModule(ctx context.Context, req *mockserver.ListModuleRequest) (*mockserver.ListModuleResponse, error) {
	return c.svc.ListModule(ctx, req)
}

func (c *MockServerController) ListInterface(ctx context.Context, req *mockserver.ListInterfaceRequest) (*mockserver.ListInterfaceResponse, error) {
	return c.svc.ListInterface(ctx, req)
}

func (c *MockServerController) ListMockRule(ctx context.Context, req *mockserver.ListMockRuleRequest) (*mockserver.ListMockRuleResponse, error) {
	return c.svc.ListMockRule(ctx, req)
}

func (c *MockServerController) DeleteMockRule(ctx context.Context, req *mockserver.DeleteMockRuleRequest) (*mockserver.DeleteMockRuleResponse, error) {
	return c.svc.DeleteMockRule(ctx, req)
}

func (c *MockServerController) ListDataTemplate(ctx context.Context, req *mockserver.ListDataTemplateRequest) (*mockserver.ListDataTemplateResponse, error) {
	return c.svc.ListDataTemplate(ctx, req)
}

func (c *MockServerController) DeleteDataTemplate(ctx context.Context, req *mockserver.DeleteDataTemplateRequest) (*mockserver.DeleteDataTemplateResponse, error) {
	return c.svc.DeleteDataTemplate(ctx, req)
}

func (c *MockServerController) GetRunpyDebug(ctx context.Context, req *mockserver.GetRunpyDebugRequest) (*mockserver.GetRunpyDebugResponse, error) {
	return c.svc.GetRunpyDebug(ctx, req)
}

func (c *MockServerController) DirectRunpyDebug(ctx context.Context, req *mockserver.DirectRunpyDebugRequest) (*mockserver.DirectRunpyDebugResponse, error) {
	return c.svc.DirectRunpyDebug(ctx, req)
}
