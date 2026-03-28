package proto

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/utils"
)

func init() {
	RegisterProtocol("http", NewHttpProtocol())
}

type HttpProtocol struct {
	// 缓存当前的 Request 用于 IsKeepAlive 判断
	currentReq *http.Request
}

func NewHttpProtocol() *HttpProtocol {
	return &HttpProtocol{}
}

func (p *HttpProtocol) Hit(ctx context.Context, reader *bufio.Reader) error {
	// 预读 4 个字节
	peekBytes, err := utils.Peek(ctx, reader, 4)
	if err != nil {
		return err
	}
	method := string(peekBytes)
	if method == "GET " || method == "POST" || method == "PUT " || method == "HEAD" || method == "DELE" || method == "OPTI" || method == "PATC" || method == "TRAC" || method == "CONN" {
		return nil
	}
	return fmt.Errorf("not http protocol")
}

// 将 HTTP Request 解析为 HttpMessage
func (p *HttpProtocol) Unpack(ctx context.Context, reader *bufio.Reader, maxMsgLen uint32) (message.IMessage, error) {
	req, err := http.ReadRequest(reader)
	if err != nil {
		return nil, err
	}
	// 简单起见，读完 Body，确保 Request 完整
	// 注意：实际场景可能需要流式处理 Body
	body, _ := io.ReadAll(req.Body)
	req.Body.Close()

	p.currentReq = req

	// 归一化处理
	httpMsg := &message.HttpMessage{
		Request:    req,
		Body:       body,
		Url:        req.URL.Path,
		Query:      req.URL.RawQuery,
		Callee:     req.Host,
		CalleeFunc: req.Method,
		Caller:     req.RemoteAddr,
	}

	// 提取 Caller (从特定 Header 提取，如果存在)
	if caller := req.Header.Get("X-Caller"); caller != "" {
		httpMsg.Caller = caller
	}
	if callerFunc := req.Header.Get("X-Caller-Func"); callerFunc != "" {
		httpMsg.CallerFunc = callerFunc
	}

	return httpMsg, nil
}

// 将 HttpMessage 转换为 HTTP Response
func (p *HttpProtocol) Pack(ctx context.Context, msg message.IMessage) ([]byte, error) {
	// 如果是 HttpMessage，可以根据 Response 字段或者 Body 构造
	if httpMsg, ok := msg.(*message.HttpMessage); ok {
		// 默认状态码为 200
		statusCode := httpMsg.StatusCode
		if statusCode == 0 {
			statusCode = http.StatusOK
		}

		// 构建状态行
		respLine := fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, http.StatusText(statusCode))

		// 构建头部
		var headers string
		// 默认 Content-Type
		hasContentType := false
		for k, v := range httpMsg.Headers {
			headers += fmt.Sprintf("%s: %s\r\n", k, v)
			if k == "Content-Type" {
				hasContentType = true
			}
		}
		if !hasContentType {
			headers += "Content-Type: text/plain\r\n"
		}

		// 添加 Content-Length
		headers += fmt.Sprintf("Content-Length: %d\r\n", httpMsg.GetDataLen())

		// 组合最终响应
		resp := fmt.Sprintf("%s%s\r\n%s", respLine, headers, httpMsg.GetData())
		return []byte(resp), nil
	}

	// 兼容旧的 Message
	resp := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: %d\r\n\r\n%s", msg.GetDataLen(), msg.GetData())
	return []byte(resp), nil
}

func (p *HttpProtocol) IsKeepAlive(ctx context.Context) bool {
	if p.currentReq != nil {
		return p.currentReq.ProtoAtLeast(1, 1) && p.currentReq.Header.Get("Connection") != "close"
	}
	return false
}
