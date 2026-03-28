package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/shuaibizhang/mockserver/internal/runpy"
	"github.com/shuaibizhang/mockserver/internal/runpy/store"
	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/log"
)

// RunpyDebugRouter 处理 Python 脚本调试请求
type RunpyDebugRouter struct {
	BaseRouter
	logStore store.ExecutionLog
}

func NewRunpyDebugRouter(logStore store.ExecutionLog) *RunpyDebugRouter {
	return &RunpyDebugRouter{
		logStore: logStore,
	}
}

func (h *RunpyDebugRouter) Handle(ctx IContext) {
	msg := ctx.GetRequest()
	httpMsg, ok := msg.(*message.HttpMessage)
	if !ok {
		return
	}

	method := httpMsg.Request.Method
	if log.ZLog != nil {
		log.ZLog.Infof(context.Background(), "runpy_debug", "receive request, method: %s, path: %s", method, httpMsg.Request.URL.Path)
	}

	// 0. 处理 CORS (预检请求)
	if strings.EqualFold(method, "OPTIONS") {
		h.sendJSON(ctx, http.StatusOK, nil)
		return
	}

	// 处理 POST 请求：直接执行脚本调试
	if strings.EqualFold(method, "POST") {
		h.handleDirectDebug(ctx, httpMsg)
		return
	}

	// 1. 获取 execution_id
	executionID := httpMsg.Request.URL.Query().Get("execution_id")
	if executionID == "" {
		h.sendError(ctx, http.StatusBadRequest, fmt.Sprintf("missing execution_id (method: %s)", method))
		return
	}

	// 2. 从数据库查询执行日志
	logModel, err := h.logStore.GetByExecutionID(context.Background(), executionID)
	if err != nil {
		h.sendError(ctx, http.StatusNotFound, fmt.Sprintf("execution log not found: %v", err))
		return
	}

	// 3. 从 ScriptManager 获取脚本内容
	mgr := runpy.GetScriptManager()
	script, err := mgr.GetScriptByMD5(logModel.ScriptMD5)
	if err != nil {
		h.sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("get script failed: %v", err))
		return
	}

	// 4. 解析请求数据和响应模板
	var reqData interface{}
	var respTemplate interface{}
	if err := json.Unmarshal([]byte(logModel.ReqData), &reqData); err != nil {
		h.sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("unmarshal req_data failed: %v", err))
		return
	}
	if err := json.Unmarshal([]byte(logModel.RespTemplate), &respTemplate); err != nil {
		// 允许 resp_template 为空或非法 JSON
		respTemplate = logModel.RespTemplate
	}

	// 5. 调用 runpy 执行脚本进行调试
	// 注意：调试执行也会产生新的 executionID，这里我们只关注结果
	result, newExecID, err := runpy.Execute(context.Background(), script, reqData, respTemplate, "")
	if err != nil {
		h.sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("execute script failed: %v", err))
		return
	}

	// 6. 返回调试结果
	respData := map[string]interface{}{
		"execution_id":     executionID,
		"new_execution_id": newExecID,
		"script":           script,
		"req_data":         reqData,
		"resp_template":    respTemplate,
		"result":           result,
	}
	h.sendJSON(ctx, http.StatusOK, respData)
}

func (h *RunpyDebugRouter) handleDirectDebug(ctx IContext, httpMsg *message.HttpMessage) {
	var req struct {
		Script       string      `json:"script"`
		ReqData      interface{} `json:"req_data"`
		RespTemplate interface{} `json:"resp_template"`
	}

	if err := json.Unmarshal(httpMsg.Body, &req); err != nil {
		h.sendError(ctx, http.StatusBadRequest, fmt.Sprintf("invalid request body: %v", err))
		return
	}

	if req.Script == "" {
		h.sendError(ctx, http.StatusBadRequest, "script is required")
		return
	}

	// 调用 ExecuteRaw 直接执行，不记日志
	result, err := runpy.ExecuteRaw(context.Background(), req.Script, req.ReqData, req.RespTemplate, "")
	if err != nil {
		h.sendError(ctx, http.StatusInternalServerError, fmt.Sprintf("execute script failed: %v", err))
		return
	}

	h.sendJSON(ctx, http.StatusOK, map[string]interface{}{
		"result": result,
	})
}

func (h *RunpyDebugRouter) sendError(ctx IContext, code int, msg string) {
	if log.ZLog != nil {
		log.ZLog.Errorf(context.Background(), "runpy_debug", "error: %s, code: %d", msg, code)
	}
	resp := map[string]interface{}{
		"error": msg,
	}
	h.sendJSON(ctx, code, resp)
}

func (h *RunpyDebugRouter) sendJSON(ctx IContext, code int, data interface{}) {
	body, _ := json.Marshal(data)
	respMsg := ctx.GetRequest().NewResponse()
	respMsg.SetData(body)
	if httpResp, ok := respMsg.(*message.HttpMessage); ok {
		httpResp.StatusCode = code
		if httpResp.Headers == nil {
			httpResp.Headers = make(map[string]string)
		}
		httpResp.Headers["Content-Type"] = "application/json"
		// 添加 CORS 头
		httpResp.Headers["Access-Control-Allow-Origin"] = "*"
		httpResp.Headers["Access-Control-Allow-Methods"] = "POST, GET, OPTIONS, PUT, DELETE"
		httpResp.Headers["Access-Control-Allow-Headers"] = "*"
		httpResp.Headers["Access-Control-Max-Age"] = "86400"
	}
	ctx.SetResponse(respMsg)
}
