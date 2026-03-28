package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	mockserver "github.com/shuaibizhang/mockserver/idl"
	data_template_store "github.com/shuaibizhang/mockserver/internal/data_template/store"
	interface_store "github.com/shuaibizhang/mockserver/internal/interface/store"
	"github.com/shuaibizhang/mockserver/internal/mock"
	"github.com/shuaibizhang/mockserver/internal/mock/types"
	module_store "github.com/shuaibizhang/mockserver/internal/module/store"
	req_rule_store "github.com/shuaibizhang/mockserver/internal/req_rule/store"
	resp_rule_store "github.com/shuaibizhang/mockserver/internal/resp_rule/store"
	"github.com/shuaibizhang/mockserver/internal/runpy"
	"github.com/shuaibizhang/mockserver/internal/store/mysql/store"
)

type MockServerService interface {
	CreateModule(ctx context.Context, req *mockserver.CreateModuleRequest) (*mockserver.CreateModuleResponse, error)
	CreateInterface(ctx context.Context, req *mockserver.CreateInterfaceRequest) (*mockserver.CreateInterfaceResponse, error)
	CreateMockRule(ctx context.Context, req *mockserver.CreateMockRuleRequest) (*mockserver.CreateMockRuleResponse, error)
	CreateDataTemplate(ctx context.Context, req *mockserver.CreateDataTemplateRequest) (*mockserver.CreateDataTemplateResponse, error)
	ListModule(ctx context.Context, req *mockserver.ListModuleRequest) (*mockserver.ListModuleResponse, error)
	ListInterface(ctx context.Context, req *mockserver.ListInterfaceRequest) (*mockserver.ListInterfaceResponse, error)
	ListMockRule(ctx context.Context, req *mockserver.ListMockRuleRequest) (*mockserver.ListMockRuleResponse, error)
	DeleteMockRule(ctx context.Context, req *mockserver.DeleteMockRuleRequest) (*mockserver.DeleteMockRuleResponse, error)
	ListDataTemplate(ctx context.Context, req *mockserver.ListDataTemplateRequest) (*mockserver.ListDataTemplateResponse, error)
	DeleteDataTemplate(ctx context.Context, req *mockserver.DeleteDataTemplateRequest) (*mockserver.DeleteDataTemplateResponse, error)
	GetRunpyDebug(ctx context.Context, req *mockserver.GetRunpyDebugRequest) (*mockserver.GetRunpyDebugResponse, error)
	DirectRunpyDebug(ctx context.Context, req *mockserver.DirectRunpyDebugRequest) (*mockserver.DirectRunpyDebugResponse, error)
}

type mockServerServiceImpl struct {
	moduleStore       module_store.Module
	interfaceStore    interface_store.APIInterface
	reqRuleStore      req_rule_store.ReqRule
	respRuleStore     resp_rule_store.RespRule
	dataTemplateStore data_template_store.DataTemplate
	logger            store.Logger
}

func NewMockServerService(
	moduleStore module_store.Module,
	interfaceStore interface_store.APIInterface,
	reqRuleStore req_rule_store.ReqRule,
	respRuleStore resp_rule_store.RespRule,
	dataTemplateStore data_template_store.DataTemplate,
	logger store.Logger,
) MockServerService {
	return &mockServerServiceImpl{
		moduleStore:       moduleStore,
		interfaceStore:    interfaceStore,
		reqRuleStore:      reqRuleStore,
		respRuleStore:     respRuleStore,
		dataTemplateStore: dataTemplateStore,
		logger:            logger,
	}
}

func (s *mockServerServiceImpl) CreateModule(ctx context.Context, req *mockserver.CreateModuleRequest) (*mockserver.CreateModuleResponse, error) {
	module := req.GetModule()
	if module == nil {
		return &mockserver.CreateModuleResponse{
			Code:    1,
			Message: "module is required",
		}, nil
	}

	now := time.Now()
	includeChibiIds := module.IncludeChibiIds
	if includeChibiIds == "" {
		includeChibiIds = "[]"
	}
	includeThriftName := module.IncludeThriftName
	if includeThriftName == "" {
		includeThriftName = "[]"
	}

	model := &module_store.ModuleModel{
		Name:              module.Name,
		DisfName:          module.DisfName,
		ServiceName:       module.ServiceName,
		ChibiID:           module.ChibiId,
		Protocol:          module.Protocol,
		Status:            module.Status,
		CreatedUser:       req.User,
		UpdatedUser:       req.User,
		CreatedTime:       now,
		UpdatedTime:       now,
		OdinName:          module.OdinName,
		Description:       module.Description,
		Port:              module.Port,
		ThriftVersion:     module.ThriftVersion,
		ThriftProtocol:    module.ThriftProtocol,
		ThriftTransport:   module.ThriftTransport,
		IncludeChibiIds:   includeChibiIds,
		IncludeChibiIds2:  includeChibiIds,
		IsInclude:         module.IsInclude,
		IncludeThriftName: includeThriftName,
	}

	if err := s.moduleStore.Save(ctx, model); err != nil {
		return nil, err
	}

	return &mockserver.CreateModuleResponse{
		Code:     0,
		Message:  "success",
		ModuleId: int64(model.ID),
	}, nil
}

func (s *mockServerServiceImpl) CreateInterface(ctx context.Context, req *mockserver.CreateInterfaceRequest) (*mockserver.CreateInterfaceResponse, error) {
	inf := req.GetInterface()
	if inf == nil {
		return &mockserver.CreateInterfaceResponse{
			Code:    1,
			Message: "interface is required",
		}, nil
	}

	now := time.Now()
	model := &interface_store.InterfaceModel{
		URL:         inf.Url,
		Method:      inf.Method,
		Name:        inf.Name,
		ModuleID:    int32(inf.ModuleId),
		Headers:     inf.Headers,
		Status:      inf.Status,
		CreatedUser: req.User,
		UpdatedUser: req.User,
		CreatedTime: now,
		UpdatedTime: now,
		Request:     inf.Request,
		Response:    inf.Response,
		Trace:       inf.Trace,
		Caller:      inf.Caller,
		Spand:       inf.Spand,
	}

	if err := s.interfaceStore.Save(ctx, model); err != nil {
		return nil, err
	}

	return &mockserver.CreateInterfaceResponse{
		Code:        0,
		Message:     "success",
		InterfaceId: int64(model.ID),
	}, nil
}

func (s *mockServerServiceImpl) CreateMockRule(ctx context.Context, req *mockserver.CreateMockRuleRequest) (*mockserver.CreateMockRuleResponse, error) {
	respRule := req.GetRespRule()
	reqRule := req.GetReqRule()
	if respRule == nil || reqRule == nil {
		return &mockserver.CreateMockRuleResponse{
			Code:    1,
			Message: "req_rule and resp_rule are required",
		}, nil
	}

	now := time.Now()
	// 1. 先保存响应规则
	respModel := &resp_rule_store.RespRuleModel{
		ID:          uint64(respRule.Id),
		ModuleID:    int32(respRule.ModuleId),
		InterfaceID: int32(respRule.InterfaceId),
		StatusCode:  respRule.StatusCode,
		Delay:       respRule.Delay,
		Resp:        respRule.Resp,
		Status:      respRule.Status,
		Name:        respRule.Name,
		Type:        respRule.Type,
		CreatedUser: req.User,
		UpdatedUser: req.User,
		CreatedTime: now,
		UpdatedTime: now,
	}
	if respRule.IsSend != 0 {
		isSend := respRule.IsSend
		respModel.IsSend = &isSend
	}

	if err := s.respRuleStore.Save(ctx, respModel); err != nil {
		return nil, err
	}

	// 2. 再保存请求匹配规则，关联响应 ID
	reqModel := &req_rule_store.ReqRuleModel{
		ID:          uint64(reqRule.Id),
		ModuleID:    int32(reqRule.ModuleId),
		InterfaceID: int32(reqRule.InterfaceId),
		Name:        reqRule.Name,
		RuleDetails: reqRule.RuleDetails,
		Status:      reqRule.Status,
		RespID:      int32(respModel.ID),
		TemplateID:  int32(reqRule.TemplateId),
		CreatedUser: req.User,
		UpdatedUser: req.User,
		CreatedTime: now,
		UpdatedTime: now,
	}

	if err := s.reqRuleStore.Save(ctx, reqModel); err != nil {
		return nil, err
	}

	// 3. 同步到 Redis
	_ = s.syncToRedis(ctx, reqModel, respModel)

	return &mockserver.CreateMockRuleResponse{
		Code:       0,
		Message:    "success",
		ReqRuleId:  int64(reqModel.ID),
		RespRuleId: int64(respModel.ID),
	}, nil
}

func (s *mockServerServiceImpl) DeleteMockRule(ctx context.Context, req *mockserver.DeleteMockRuleRequest) (*mockserver.DeleteMockRuleResponse, error) {
	// 1. 先查询请求规则以找到关联的响应规则 ID
	reqRule, err := s.reqRuleStore.Query(ctx, uint64(req.ReqRuleId))
	if err != nil {
		return &mockserver.DeleteMockRuleResponse{
			Code:    1,
			Message: "rule not found",
		}, nil
	}

	// 2. 逻辑删除请求规则 (status = 2)
	reqRule.Status = 2
	if err := s.reqRuleStore.Save(ctx, reqRule); err != nil {
		return nil, err
	}

	// 3. 逻辑删除响应规则 (status = 2)
	respRule, err := s.respRuleStore.Query(ctx, uint64(reqRule.RespID))
	if err == nil {
		respRule.Status = 2
		_ = s.respRuleStore.Save(ctx, respRule)
	}

	// 4. 同步到 Redis
	_ = s.syncToRedis(ctx, reqRule, respRule)

	return &mockserver.DeleteMockRuleResponse{
		Code:    0,
		Message: "success",
	}, nil
}

func (s *mockServerServiceImpl) DeleteDataTemplate(ctx context.Context, req *mockserver.DeleteDataTemplateRequest) (*mockserver.DeleteDataTemplateResponse, error) {
	s.logger.Info(ctx, "DeleteDataTemplate called", "req", req)
	// 1. 查询模板
	template, err := s.dataTemplateStore.Query(ctx, uint64(req.TemplateId))
	if err != nil {
		s.logger.Error(ctx, "DeleteDataTemplate query failed", "template_id", req.TemplateId, "error", err)
		return &mockserver.DeleteDataTemplateResponse{
			Code:    1,
			Message: "template not found",
		}, nil
	}

	// 2. 逻辑删除模板 (status = 2)
	template.Status = 2
	template.UpdateTime = time.Now()
	if err := s.dataTemplateStore.Save(ctx, template); err != nil {
		s.logger.Error(ctx, "DeleteDataTemplate save failed", "template_id", req.TemplateId, "error", err)
		return nil, err
	}
	s.logger.Info(ctx, "DeleteDataTemplate success", "template_id", req.TemplateId)
	return &mockserver.DeleteDataTemplateResponse{
		Code:    0,
		Message: "success",
	}, nil
}

func (s *mockServerServiceImpl) GetRunpyDebug(ctx context.Context, req *mockserver.GetRunpyDebugRequest) (*mockserver.GetRunpyDebugResponse, error) {
	if req.ExecutionId == "" {
		return &mockserver.GetRunpyDebugResponse{Code: 1, Message: "missing execution_id"}, nil
	}

	logStore := runpy.GetLogStore()
	logModel, err := logStore.GetByExecutionID(ctx, req.ExecutionId)
	if err != nil {
		return nil, fmt.Errorf("execution log not found: %v", err)
	}

	mgr := runpy.GetScriptManager()
	script, err := mgr.GetScriptByMD5(logModel.ScriptMD5)
	if err != nil {
		return nil, fmt.Errorf("get script failed: %v", err)
	}

	var reqData interface{}
	var respTemplate interface{}
	if err := json.Unmarshal([]byte(logModel.ReqData), &reqData); err != nil {
		return nil, fmt.Errorf("unmarshal req_data failed: %v", err)
	}
	if err := json.Unmarshal([]byte(logModel.RespTemplate), &respTemplate); err != nil {
		respTemplate = logModel.RespTemplate
	}

	result, newExecID, err := runpy.Execute(ctx, script, reqData, respTemplate, "")
	if err != nil {
		return nil, fmt.Errorf("execute script failed: %v", err)
	}

	resultBytes, _ := json.Marshal(result)

	return &mockserver.GetRunpyDebugResponse{
		Code:           0,
		Message:        "success",
		ExecutionId:    req.ExecutionId,
		NewExecutionId: newExecID,
		Script:         script,
		ReqData:        logModel.ReqData,
		RespTemplate:   logModel.RespTemplate,
		Result:         string(resultBytes),
	}, nil
}

func (s *mockServerServiceImpl) DirectRunpyDebug(ctx context.Context, req *mockserver.DirectRunpyDebugRequest) (*mockserver.DirectRunpyDebugResponse, error) {
	if req.Script == "" {
		return &mockserver.DirectRunpyDebugResponse{Code: 1, Message: "script is required"}, nil
	}

	var reqData interface{}
	var respTemplate interface{}

	if req.ReqData != "" {
		if err := json.Unmarshal([]byte(req.ReqData), &reqData); err != nil {
			return nil, fmt.Errorf("invalid req_data: %v", err)
		}
	}

	if req.RespTemplate != "" {
		if err := json.Unmarshal([]byte(req.RespTemplate), &respTemplate); err != nil {
			return nil, fmt.Errorf("invalid resp_template: %v", err)
		}
	}

	result, err := runpy.ExecuteRaw(ctx, req.Script, reqData, respTemplate, "")
	if err != nil {
		return nil, fmt.Errorf("execute script failed: %v", err)
	}

	resultBytes, _ := json.Marshal(result)

	return &mockserver.DirectRunpyDebugResponse{
		Code:    0,
		Message: "success",
		Result:  string(resultBytes),
	}, nil
}

func (s *mockServerServiceImpl) CreateDataTemplate(ctx context.Context, req *mockserver.CreateDataTemplateRequest) (*mockserver.CreateDataTemplateResponse, error) {
	template := req.GetTemplate()
	if template == nil {
		return &mockserver.CreateDataTemplateResponse{
			Code:    1,
			Message: "template is required",
		}, nil
	}

	now := time.Now()
	model := &data_template_store.DataTemplateModel{
		Name:            template.Name,
		InterfaceID:     int32(template.InterfaceId),
		Data:            template.Data,
		Creator:         req.User,
		CurrentOperator: req.User,
		CreateTime:      now,
		UpdateTime:      now,
		Status:          template.Status,
		Description:     template.Description,
	}

	if err := s.dataTemplateStore.Save(ctx, model); err != nil {
		return nil, err
	}

	return &mockserver.CreateDataTemplateResponse{
		Code:       0,
		Message:    "success",
		TemplateId: int64(model.ID),
	}, nil
}

func (s *mockServerServiceImpl) ListModule(ctx context.Context, req *mockserver.ListModuleRequest) (*mockserver.ListModuleResponse, error) {
	cond := store.NewCond().WhereNot("status", int32(2))
	if req.Name != "" {
		cond.Like("name", "%"+req.Name+"%")
	}

	list, err := s.moduleStore.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	var modules []*mockserver.ModuleInfo
	for _, m := range list {
		if m.Status == 2 {
			continue
		}
		modules = append(modules, &mockserver.ModuleInfo{
			Id:                int64(m.ID),
			Name:              m.Name,
			DisfName:          m.DisfName,
			ServiceName:       m.ServiceName,
			ChibiId:           m.ChibiID,
			Protocol:          m.Protocol,
			Status:            m.Status,
			OdinName:          m.OdinName,
			Description:       m.Description,
			Port:              m.Port,
			ThriftVersion:     m.ThriftVersion,
			ThriftProtocol:    m.ThriftProtocol,
			ThriftTransport:   m.ThriftTransport,
			IncludeChibiIds:   m.IncludeChibiIds,
			IsInclude:         m.IsInclude,
			IncludeThriftName: m.IncludeThriftName,
		})
	}

	return &mockserver.ListModuleResponse{
		Code:    0,
		Message: "success",
		Modules: modules,
	}, nil
}

func (s *mockServerServiceImpl) ListInterface(ctx context.Context, req *mockserver.ListInterfaceRequest) (*mockserver.ListInterfaceResponse, error) {
	cond := store.NewCond().WhereNot("status", int32(2))
	if req.ModuleId != 0 {
		cond.Where("module_id", req.ModuleId)
	}

	list, err := s.interfaceStore.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	var interfaces []*mockserver.InterfaceInfo
	for _, i := range list {
		if i.Status == 2 {
			continue
		}
		interfaces = append(interfaces, &mockserver.InterfaceInfo{
			Id:       int64(i.ID),
			Url:      i.URL,
			Method:   i.Method,
			Name:     i.Name,
			ModuleId: int64(i.ModuleID),
			Headers:  i.Headers,
			Status:   i.Status,
			Request:  i.Request,
			Response: i.Response,
			Trace:    i.Trace,
			Caller:   i.Caller,
			Spand:    i.Spand,
		})
	}

	return &mockserver.ListInterfaceResponse{
		Code:       0,
		Message:    "success",
		Interfaces: interfaces,
	}, nil
}

func (s *mockServerServiceImpl) ListMockRule(ctx context.Context, req *mockserver.ListMockRuleRequest) (*mockserver.ListMockRuleResponse, error) {
	cond := store.NewCond().WhereNot("status", int32(2))
	s.logger.Info(ctx, "ListMockRule applied filter", "where_not_status", 2, "cond", cond)
	if req.InterfaceId != 0 {
		cond.Where("interface_id", req.InterfaceId)
	}

	reqList, err := s.reqRuleStore.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	var rules []*mockserver.MockRuleDetail
	for _, r := range reqList {
		// 再次显式校验 status，防止 WhereNot 在某些场景下失效
		if r.Status == 2 {
			continue
		}
		resp, err := s.respRuleStore.Query(ctx, uint64(r.RespID))
		if err != nil {
			s.logger.Error(ctx, "Query resp rule failed", "resp_id", r.RespID, "error", err)
			continue // 忽略不存在响应的规则
		}

		if resp.Status == 2 {
			continue // 响应规则已标记删除，跳过该 mock 规则
		}

		var isSend int32
		if resp.IsSend != nil {
			isSend = *resp.IsSend
		}

		rules = append(rules, &mockserver.MockRuleDetail{
			ReqRule: &mockserver.ReqRuleInfo{
				Id:          int64(r.ID),
				ModuleId:    int64(r.ModuleID),
				InterfaceId: int64(r.InterfaceID),
				Name:        r.Name,
				RuleDetails: r.RuleDetails,
				Status:      r.Status,
				RespId:      int64(r.RespID),
				TemplateId:  int64(r.TemplateID),
			},
			RespRule: &mockserver.RespRuleInfo{
				Id:          int64(resp.ID),
				ModuleId:    int64(resp.ModuleID),
				InterfaceId: int64(resp.InterfaceID),
				StatusCode:  resp.StatusCode,
				Delay:       resp.Delay,
				Resp:        resp.Resp,
				Status:      resp.Status,
				Name:        resp.Name,
				IsSend:      isSend,
				Type:        resp.Type,
			},
		})
	}

	return &mockserver.ListMockRuleResponse{
		Code:    0,
		Message: "success",
		Rules:   rules,
	}, nil
}

func (s *mockServerServiceImpl) ListDataTemplate(ctx context.Context, req *mockserver.ListDataTemplateRequest) (*mockserver.ListDataTemplateResponse, error) {
	cond := store.NewCond().WhereNot("status", int32(2))
	if req.InterfaceId != 0 {
		cond.Where("interface_id", req.InterfaceId)
	}
	list, err := s.dataTemplateStore.List(ctx, cond)
	if err != nil {
		return nil, err
	}

	templates := make([]*mockserver.DataTemplateInfo, 0, len(list))
	for _, m := range list {
		// 再次显式校验 status，防止 WhereNot 在某些场景下失效
		if m.Status == 2 {
			continue
		}
		templates = append(templates, &mockserver.DataTemplateInfo{
			Id:          int64(m.ID),
			Name:        m.Name,
			InterfaceId: int64(m.InterfaceID),
			Data:        m.Data,
			Status:      m.Status,
			Description: m.Description,
		})
	}

	return &mockserver.ListDataTemplateResponse{
		Code:      0,
		Message:   "success",
		Templates: templates,
	}, nil
}

func (s *mockServerServiceImpl) syncToRedis(ctx context.Context, reqModel *req_rule_store.ReqRuleModel, respModel *resp_rule_store.RespRuleModel) error {
	if reqModel == nil || respModel == nil {
		return nil
	}

	// 1. 解析 RuleDetails
	var details struct {
		Trace struct {
			JsonPath string `json:"jsonPath"`
			Value    string `json:"value"`
		} `json:"trace"`
		Caller struct {
			JsonPath string `json:"jsonPath"`
			Value    string `json:"value"`
		} `json:"caller"`
		Headers []struct {
			Key       string      `json:"key"`
			Condition string      `json:"condition"`
			Value     interface{} `json:"value"`
		} `json:"headers"`
		Body []struct {
			Key       string      `json:"key"`
			Condition string      `json:"condition"`
			Value     interface{} `json:"value"`
		} `json:"body"`
	}

	if err := json.Unmarshal([]byte(reqModel.RuleDetails), &details); err != nil {
		s.logger.Error(ctx, "Failed to unmarshal rule details for redis sync", "req_id", reqModel.ID, "error", err)
	}

	// 2. 构造 MockRuleCondition
	cond := types.MockRuleCondition{
		Trace:  details.Trace.Value,
		Callee: details.Caller.Value,
	}

	for _, h := range details.Headers {
		cond.Header = append(cond.Header, &types.KCV{
			Key:       h.Key,
			Condition: h.Condition,
			Value:     h.Value,
		})
	}
	for _, b := range details.Body {
		cond.Body = append(cond.Body, &types.KCV{
			Key:       b.Key,
			Condition: b.Condition,
			Value:     b.Value,
		})
	}

	// 3. 构造 MockRule
	mockRule := types.MockRule{
		ID:                fmt.Sprintf("%d", reqModel.ID),
		MockRuleCondition: cond,
		Resp:              respModel.Resp,
		RespType:          int(respModel.Type),
		StatusCode:        int(respModel.StatusCode),
		Delayed:           int(respModel.Delay),
		Status:            reqModel.Status,
		TracePath:         details.Trace.JsonPath,
		CallerPath:        details.Caller.JsonPath,
	}

	// 4. 保存到 Redis
	mockHandler := mock.NewTempStaticMock()
	if err := mockHandler.SetMockRule(mockRule); err != nil {
		s.logger.Error(ctx, "Failed to sync mock rule to redis", "req_id", reqModel.ID, "error", err)
		return err
	}

	s.logger.Info(ctx, "Successfully synced mock rule to redis", "req_id", reqModel.ID, "status", reqModel.Status)
	return nil
}
