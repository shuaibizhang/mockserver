# runpy: 高性能、安全、可扩展的 Python 脚本执行引擎

`runpy` 是一个专为 Go 项目设计的轻量级 Python 脚本执行中间件。它解决了在分布式系统中动态执行 Python 代码时常见的并发限制、数据精度丢失、稳定性差及链路追踪缺失等痛点。

---

## 🚀 核心痛点与解决方案

| 痛点 | `runpy` 解决方案 |
| :--- | :--- |
| **Python GIL 并发瓶颈** | **多进程 Worker 池**：自动启动多个 Python 进程（根据 CPU 核心数动态调整），实现真正的多核并行执行，绕过 GIL 限制。 |
| **JSON 大数精度丢失** | **精度保护序列化**：Python 侧使用原生 `int` 处理大数，返回时通过自定义 `SafeJSONEncoder` 确保 ID、金额等大数精度不丢失。 |
| **脚本执行挂死/死循环** | **30s 强制熔断**：每个脚本在独立的线程池中运行，并受 30 秒硬超时限制，超时自动熔断并释放资源，防止阻塞宿主进程。 |
| **服务发现与端口管理** | **Unix Domain Socket (UDS)**：使用文件套接字通信，无需管理端口、无需服务发现，避免端口冲突，且通信延迟更低。 |
| **链路追踪缺失** | **TraceID 自动透传**：自动从 Go `context` 提取 TraceID 并通过 HTTP Header 注入 Python 执行环境，实现全链路日志关联。 |
| **部署复杂/环境依赖** | **Go 嵌入式集成**：通过 `go:embed` 将 Python 服务脚本嵌入二进制，启动时自动分发，实现“即插即用”。 |

---

## 🏗️ 组件架构与职责

### 1. `runpy.go` (调度层)
- **进程管理**：负责 Worker 进程池的生命周期管理（启动、健康检查、自动重置）。
- **负载均衡**：使用 Round-Robin (轮询) 算法将请求均匀分发到不同的 Python Worker。
- **安全兜底**：实现 Panic 恢复机制，确保脚本执行异常不会导致 Go 宿主进程崩溃。

### 2. `server.py` (执行层)
- **UDS HTTP Server**：监听 Unix Socket，接收并解析执行请求。
- **动态编译缓存**：对脚本内容进行 MD5 校验，使用 `compile()` 缓存编译后的字节码，提高重复执行效率。
- **安全沙箱环境**：在独立的 `globals_dict` 中执行脚本，并注入 TraceID 和超时保护。

### 3. `script_manager.go` (存储层)
- **脚本分发**：负责将动态生成的脚本内容持久化到临时目录，并提供 MD5 寻址能力，避免重复读写。

---

## 🔄 执行流程

1. **初始化**：Go 调用 `Execute` 时，`ensurePoolRunning` 检查进程池。若未运行，则根据 CPU 核心数启动 N 个 `server.py` 实例，每个实例监听一个独立的 `.sock` 文件。
2. **脚本准备**：`ScriptManager` 将脚本内容写入文件系统并计算 MD5。
3. **请求分发**：通过轮询算法选出一个空闲或活跃的 Worker。
4. **数据传输**：Go 将 `req` 和 `respTemplate` 序列化为 JSON，通过 Unix Socket 发送 HTTP POST 请求。
5. **执行保护**：
   - Python 接收请求，在 `ThreadPoolExecutor` 中运行脚本。
   - 脚本中必须包含 `DoAction(req, resp)` 函数作为入口。
   - 开启 30s 计时器，超时则抛出 `TimeoutError`。
6. **结果返回**：Python 使用 `SafeJSONEncoder` 序列化执行结果，Go 侧通过 `json.Number` 保持精度并返回。

---

## 🛠️ 如何使用

### 1. 定义 Python 脚本
脚本必须实现 `DoAction` 函数，接收两个参数并返回结果。

#### **参数结构说明**
Python 侧收到的 `req` 具有固定的结构，确保了业务数据与系统参数的完全隔离：

- `req["request"]`: 业务请求数据（对应 Go 端传入 `req` map 中的 `body` 或 `query` 内容）。
- `req["extra_params"]`: 额外参数字符串（对应 Go 端 `Execute` 函数的最后一个参数）。
- `trace_id`: **全局变量**，可直接在脚本任何位置使用。

#### **代码示例**
```python
# 示例：处理订单数据
def DoAction(req, resp):
    # 1. 获取业务请求数据
    biz_data = req.get("request", {})
    order_id = biz_data.get("order_id")
    
    # 2. 获取额外参数信息
    extra = req.get("extra_params")
    
    # 3. 构造并返回结果
    result = {
        "processed_id": order_id,
        "is_vip": "vip" in (extra or ""),
        "trace": trace_id # 直接使用全局注入的 trace_id
    }
    return result
```

### 2. Go 侧调用

```go
import "git.xiaojukeji.com/nuwa/testing/pinocchio/internal/runpy"

func MyBusinessLogic(ctx context.Context) {
    script := `def DoAction(req, resp): ...`
    req := map[string]interface{}{"order_id": 1234567890123456789}
    
    // 调用执行
    result, executionID, err := runpy.Execute(ctx, script, req, nil, "extra_info")
    if err != nil {
        log.Errorf("Execution failed: %v", err)
        return
    }
    
    fmt.Printf("Result: %+v, ExecutionID: %s\n", result, executionID)
}
```

### 3. 可观测性与日志追溯
`runpy` 提供了全链路的日志追踪能力，方便在 Go 端和 Python 端关联定位问题。

#### **TraceID 追溯**
- **Go 侧日志**：每次执行开始、成功、失败都会记录在 `runpy` 标签下，包含 `trace_id` 和执行耗时。
- **Python 侧日志**：Python 脚本中的 `print()` 输出会被自动捕获，并统一加上 `[TraceID: xxx] [Python]` 前缀。
- **全局变量**：脚本内可直接使用 `trace_id` 变量。

#### **查看日志示例**
```text
# Go 侧日志
{"level":"info","msg":"runpy execution start","trace_id":"a1b2c3d4...","worker_id":1}
# Python 侧日志 (自动带上前缀)
[TraceID: a1b2c3d4...] [Python] Start executing script md5: 5d41402abc4b2a76b9719d911017c592
[TraceID: a1b2c3d4...] [Python] processing order: 12345
# Go 侧成功日志
{"level":"info","msg":"runpy execution success","trace_id":"a1b2c3d4...","cost":"15.5ms"}
```

### 4. 性能优化建议

---

## ⚠️ 注意事项
- **环境要求**：宿主机需安装 `python3` 环境。
- **函数入口**：脚本入口函数名必须为 `DoAction`。
- **并发控制**：默认并发上限受 CPU 核心数限制，可在 `runpy.go` 中修改 `defaultPoolSize`。