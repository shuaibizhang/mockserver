package runpy

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecute_Basic(t *testing.T) {
	script := `
def DoAction(req, resp):
    request = req.get("request", {})
    name = request.get("name", "world")
    return {"message": f"hello {name}"}
`
	req := map[string]interface{}{
		"body": map[string]interface{}{
			"name": "pinocchio",
		},
	}
	ctx := context.Background()
	res, execID, err := Execute(ctx, script, req, nil, "")
	require.NoError(t, err)
	assert.NotEmpty(t, execID)

	resMap, ok := res.(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "hello pinocchio", resMap["message"])
}

func TestExecute_Precision(t *testing.T) {
	// 测试超大整数精度保护 (Int64)
	bigID := "1234567890123456789"
	script := `
def DoAction(req, resp):
    request = req.get("request", {})
    order_id = request.get("order_id")
    return {"received_id": order_id, "type": str(type(order_id))}
`
	// 模拟从 JSON 中解析出来的 Number 类型
	req := map[string]interface{}{
		"body": map[string]interface{}{
			"order_id": json.Number(bigID),
		},
	}
	ctx := context.Background()
	res, _, err := Execute(ctx, script, req, nil, "")
	require.NoError(t, err)

	resMap, ok := res.(map[string]interface{})
	require.True(t, ok)

	// 验证回传的是否保持了精度（Go 侧会解析为 json.Number）
	receivedID, ok := resMap["received_id"].(json.Number)
	require.True(t, ok, "received_id should be json.Number")
	assert.Equal(t, bigID, receivedID.String())
	assert.Contains(t, resMap["type"], "int")
}

func TestExecute_Timeout(t *testing.T) {
	// 测试 30s 超时熔断
	script := `
import time
def DoAction(req, resp):
    time.sleep(2) # Python 中是 time.sleep 而不是 time.Sleep
    return {"status": "done"}
`
	req := map[string]interface{}{
		"body": map[string]interface{}{},
	}

	// 设置一个更短的 context 超时来测试
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, _, err := Execute(ctx, script, req, nil, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestExecute_ExtraParams(t *testing.T) {
	script := `
def DoAction(req, resp):
    extra = req.get("extra_params")
    return {"extra": extra}
`
	req := map[string]interface{}{"body": map[string]interface{}{}}
	extra := "test_extra"
	res, _, err := Execute(context.Background(), script, req, nil, extra)
	require.NoError(t, err)

	resMap := res.(map[string]interface{})
	assert.Equal(t, extra, resMap["extra"])
}

func TestExecute_Concurrency(t *testing.T) {
	// 测试进程池并发执行
	script := `
import time
def DoAction(req, resp):
    time.sleep(0.1)
    request = req.get("request", {})
    return {"id": request.get("id")}
`
	ctx := context.Background()
	var wg sync.WaitGroup
	count := 10
	results := make(chan interface{}, count)

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := map[string]interface{}{
				"body": map[string]interface{}{"id": idx},
			}
			res, _, err := Execute(ctx, script, req, nil, "")
			if err == nil {
				results <- res
			} else {
				fmt.Printf("Worker %d failed: %v\n", idx, err)
			}
		}(i)
	}

	wg.Wait()
	close(results)

	assert.Equal(t, count, len(results))
}

func TestExecute_ErrorHandling(t *testing.T) {
	// 测试 Python 语法错误
	script := `
def DoAction(req, resp):
    return 1 / 0 # 除零错误
`
	req := map[string]interface{}{"body": map[string]interface{}{}}
	_, _, err := Execute(context.Background(), script, req, nil, "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ZeroDivisionError")
}

func TestExecute_NilHandling(t *testing.T) {
	// 测试 Nil 输入
	script := `
def DoAction(req, resp):
    return {"req_is_dict": isinstance(req, dict), "resp_is_dict": isinstance(resp, dict)}
`
	// 构造一个空的 req
	req := map[string]interface{}{"body": nil}
	res, _, err := Execute(context.Background(), script, req, nil, "")
	require.NoError(t, err)

	resMap := res.(map[string]interface{})
	assert.True(t, resMap["req_is_dict"].(bool))
	assert.True(t, resMap["resp_is_dict"].(bool))
}
