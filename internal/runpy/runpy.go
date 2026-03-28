package runpy

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/shuaibizhang/mockserver/internal/runpy/store"
	mysqlstore "github.com/shuaibizhang/mockserver/internal/store/mysql/store"
	"github.com/shuaibizhang/mockserver/internal/trace"
	"github.com/shuaibizhang/mockserver/log"
)

//go:embed server.py
var pythonServerSource string

const (
	defaultPoolSize = 4 // 默认启动 4 个 Python 进程
)

type pythonWorker struct {
	cmd        *exec.Cmd
	socketPath string
	client     *http.Client
}

var (
	pool       []*pythonWorker
	serverPath = filepath.Join(os.TempDir(), "mockserver_python_server.py")
	mu         sync.Mutex
	currWorker uint64
	logStore   store.ExecutionLog // 脚本执行日志存储
)

// Init 初始化 runpy 组件，包括数据库存储等
func Init(s *mysqlstore.Store) {
	mu.Lock()
	defer mu.Unlock()
	logStore = store.NewExecutionLog(s)
}

// GetLogStore 获取执行日志存储实例
func GetLogStore() store.ExecutionLog {
	return logStore
}

// ExecuteRaw 直接执行 Python 脚本，不记录日志到数据库
func ExecuteRaw(ctx context.Context, script string, req interface{}, respTemplate interface{}, extraData string) (finalResult interface{}, err error) {
	start := time.Now()
	traceID, _ := ctx.Value("trace_id").(string)

	// 1. 确保 Worker 池已启动
	if err := ensurePoolRunning(); err != nil {
		return nil, err
	}

	// 随机选择一个 Worker
	workerIdx := rand.Intn(len(pool))
	worker := pool[workerIdx]

	// 处理输入数据
	var pythonReq interface{}
	if reqMap, ok := req.(map[string]interface{}); ok {
		// 如果输入已经是封装好的格式 (来自调试 UI)，则直接透传
		_, hasRequest := reqMap["request"]
		_, hasExtra := reqMap["extra_params"]
		if hasRequest && hasExtra {
			pythonReq = reqMap
		} else {
			// 否则尝试从中提取 body
			body := reqMap["body"]
			if body == nil {
				body = req // 如果没有 body，尝试使用整个 map
			}
			pythonReq = map[string]interface{}{
				"request":      body,
				"extra_params": extraData,
			}
		}
	} else {
		// 非 map 类型，进行基础封装
		pythonReq = map[string]interface{}{
			"request":      req,
			"extra_params": extraData,
		}
	}

	// 2. 准备脚本文件缓存
	mgr := GetScriptManager()
	md5Str, scriptPath, err := mgr.PrepareScript(script)
	if err != nil {
		return nil, err
	}

	// 3. 发送 HTTP 请求到 Python Worker (Unix Domain Socket)
	payload, err := json.Marshal(map[string]interface{}{
		"md5":  md5Str,
		"path": scriptPath,
		"req":  pythonReq,
		"resp": respTemplate,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "http://localhost/execute", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create http request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if traceID != "" {
		httpReq.Header.Set("X-Trace-Id", traceID)
	}

	resp, err := worker.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request python worker %d failed: %w", workerIdx, err)
	}
	defer resp.Body.Close()

	// 4. 解析结果
	var result struct {
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response failed: %w", err)
	}

	cost := time.Since(start)
	if result.Status == "error" {
		if log.ZLog != nil {
			log.ZLog.Errorf(ctx, "runpy_raw", "script error, trace_id=%s, error=%s, cost=%v", traceID, result.Error, cost)
		}
		return nil, fmt.Errorf("python error: %s", result.Error)
	}

	d := json.NewDecoder(bytes.NewReader(result.Result))
	d.UseNumber()
	if err := d.Decode(&finalResult); err != nil {
		return nil, fmt.Errorf("decode script result failed: %w", err)
	}

	return finalResult, nil
}

// Execute 执行 Python 脚本
func Execute(ctx context.Context, script string, req interface{}, respTemplate interface{}, extraData string) (finalResult interface{}, executionID string, err error) {
	// Panic 恢复
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in runpy2.Execute: %v", r)
		}
	}()

	// 生成唯一的执行 ID
	executionID = uuid.New().String()

	// 提取 TraceID 用于透传
	traceID := ""
	if traceInfo, ok := ctx.Value(trace.TraceCtx).(*trace.TraceCtxInfo); ok {
		traceID = traceInfo.GetTraceId()
	}

	start := time.Now()

	// 确保服务器池运行
	if err = ensurePoolRunning(); err != nil {
		return nil, executionID, err
	}

	// 轮询选择一个 Worker
	workerIdx := atomic.AddUint64(&currWorker, 1) % uint64(len(pool))
	worker := pool[workerIdx]

	if log.ZLog != nil {
		log.ZLog.Infof(ctx, "runpy2", "execution start, trace_id=%s, execution_id=%s, worker_id=%d", traceID, executionID, int(workerIdx))
	}

	// 1. 数据处理 & 精度保护
	reqMap, ok := req.(map[string]interface{})
	if !ok {
		return nil, executionID, fmt.Errorf("req must be map[string]interface{}")
	}

	var pythonReq interface{}
	if body, exists := reqMap["body"]; exists && body != nil {
		pythonReq = body
	} else if query, exists := reqMap["query"]; exists && query != nil {
		pythonReq = query
	} else {
		pythonReq = make(map[string]interface{})
	}

	// 注入 request 和 extra_params
	pythonReq = map[string]interface{}{
		"request":      pythonReq,
		"extra_params": extraData,
	}

	// 2. 准备脚本文件缓存
	mgr := GetScriptManager()
	md5Str, scriptPath, err := mgr.PrepareScript(script)
	if err != nil {
		return nil, executionID, err
	}

	// 记录脚本执行参数到 MySQL (异步，不阻塞主流程)
	if logStore != nil {
		go func(r interface{}, rt interface{}, execID string, md5 string) {
			reqJSON, _ := json.Marshal(r)
			respJSON, _ := json.Marshal(rt)

			logModel := &store.ExecutionLogModel{
				ExecutionID:  execID,
				ScriptMD5:    md5,
				ReqData:      string(reqJSON),
				RespTemplate: string(respJSON),
				CreatedTime:  time.Now(),
			}
			_ = logStore.Save(context.Background(), logModel)
		}(pythonReq, respTemplate, executionID, md5Str)
	}

	// 3. 发送 HTTP 请求到 Python Worker (Unix Domain Socket)
	payload, err := json.Marshal(map[string]interface{}{
		"md5":  md5Str,
		"path": scriptPath,
		"req":  pythonReq,
		"resp": respTemplate,
	})
	if err != nil {
		return nil, executionID, fmt.Errorf("marshal request failed: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", "http://localhost/execute", bytes.NewReader(payload))
	if err != nil {
		return nil, executionID, fmt.Errorf("create http request failed: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if traceID != "" {
		httpReq.Header.Set("X-Trace-Id", traceID)
	}

	resp, err := worker.client.Do(httpReq)
	if err != nil {
		if log.ZLog != nil {
			log.ZLog.Errorf(ctx, "runpy2", "execution failed, trace_id=%s, execution_id=%s, error=%v, cost=%v", traceID, executionID, err, time.Since(start))
		}
		return nil, executionID, fmt.Errorf("request python worker %d failed: %w", workerIdx, err)
	}
	defer resp.Body.Close()

	// 4. 解析结果
	var result struct {
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, executionID, fmt.Errorf("decode response failed: %w", err)
	}

	cost := time.Since(start)
	if result.Status == "error" {
		if log.ZLog != nil {
			log.ZLog.Errorf(ctx, "runpy2", "script error, trace_id=%s, execution_id=%s, error=%s, cost=%v", traceID, executionID, result.Error, cost)
		}
		return nil, executionID, fmt.Errorf("python error: %s", result.Error)
	}

	if log.ZLog != nil {
		log.ZLog.Infof(ctx, "runpy2", "execution success, trace_id=%s, execution_id=%s, cost=%v", traceID, executionID, cost)
	}

	d := json.NewDecoder(bytes.NewReader(result.Result))
	d.UseNumber()
	if err := d.Decode(&finalResult); err != nil {
		return nil, executionID, fmt.Errorf("decode script result failed: %w", err)
	}

	return finalResult, executionID, nil
}

func ensurePoolRunning() error {
	mu.Lock()
	defer mu.Unlock()

	// 1. 检查池是否已初始化且全部存活
	if len(pool) > 0 {
		allAlive := true
		for _, w := range pool {
			if w.cmd == nil || w.cmd.Process == nil || w.cmd.Process.Signal(syscall.Signal(0)) != nil {
				allAlive = false
				break
			}
		}
		if allAlive {
			return nil
		}

		// 发现有 Worker 挂了，清理旧池
		for _, w := range pool {
			if w.cmd != nil && w.cmd.Process != nil {
				w.cmd.Process.Kill()
			}
			os.Remove(w.socketPath)
		}
		pool = nil
	}

	// 2. 准备并写入 Python 服务器脚本
	if err := os.WriteFile(serverPath, []byte(pythonServerSource), 0644); err != nil {
		return fmt.Errorf("write python server script failed: %w", err)
	}

	// 3. 初始化 Worker 池
	poolSize := defaultPoolSize
	if numCPU := runtime.NumCPU(); numCPU > poolSize {
		poolSize = numCPU
	}
	if poolSize > 8 {
		poolSize = 8 // 上限控制，避免过度竞争
	}

	newPool := make([]*pythonWorker, poolSize)
	for i := 0; i < poolSize; i++ {
		sockPath := filepath.Join(os.TempDir(), fmt.Sprintf("mockserver_python_%d.sock", i))
		os.Remove(sockPath)

		cmd := exec.Command("python3", serverPath, sockPath)
		cmd.Stderr = os.Stderr
		cmd.Stdout = os.Stdout

		if err := cmd.Start(); err != nil {
			return fmt.Errorf("start python worker %d failed: %w", i, err)
		}

		client := &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					return (&net.Dialer{}).DialContext(ctx, "unix", sockPath)
				},
				MaxIdleConns:      50, // 提高并发连接数
				IdleConnTimeout:   90 * time.Second,
				DisableKeepAlives: false,
			},
			Timeout: 35 * time.Second, // 略大于 Python 内部的 30s 超时
		}

		newPool[i] = &pythonWorker{
			cmd:        cmd,
			socketPath: sockPath,
			client:     client,
		}
	}

	// 4. 等待所有 Socket 就绪
	for i := 0; i < 50; i++ {
		allReady := true
		for _, w := range newPool {
			if _, err := os.Stat(w.socketPath); err != nil {
				allReady = false
				break
			}
		}
		if allReady {
			pool = newPool
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("python pool start timeout")
}
