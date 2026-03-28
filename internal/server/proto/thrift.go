package proto

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"

	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/utils"
)

func init() {
	RegisterProtocol("thrift", NewThriftProtocol())
}

type ThriftProtocol struct{}

func NewThriftProtocol() *ThriftProtocol {
	return &ThriftProtocol{}
}

func (p *ThriftProtocol) Hit(ctx context.Context, reader *bufio.Reader) error {
	// Thrift framed transport 头部通常以 0x8001 开头 (版本号)
	// 或者前4字节是长度 (framed)
	// 这里做一个简单的启发式检测：预读 6 个字节
	// 字节 0-3: 长度 (大端)
	// 字节 4-5: 版本 (0x8001)
	peekBytes, err := utils.Peek(ctx, reader, 6)
	if err != nil {
		return err
	}

	// 检查版本号 0x8001
	if peekBytes[4] == 0x80 && peekBytes[5] == 0x01 {
		return nil
	}
	return fmt.Errorf("not thrift protocol")
}

func (p *ThriftProtocol) Unpack(ctx context.Context, reader *bufio.Reader, maxMsgLen uint32) (message.IMessage, error) {
	// 这里需要真正的 Thrift 解析逻辑
	// 暂时只读取所有数据模拟
	// 注意：实际 Thrift 应该先读 Frame 长度，再读 Body
	// 简单起见，我们假设是 Framed Transport，先读 4 字节长度

	lenBytes, err := utils.Peek(ctx, reader, 4)
	if err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(lenBytes)

	// 读取 4字节长度 + length 字节 Body
	totalLen := 4 + int(length)
	data, err := utils.ReadN(ctx, reader, totalLen)
	if err != nil {
		return nil, err
	}
	msg := &message.Message{
		ID:     message.MsgID_THRIFT, // 使用 Thrift ID
		Length: uint32(totalLen),
		Data:   data,
	}

	// 归一化处理
	msg.SetUrl("thrift://framed")
	// Thrift 版本号 0x8001
	msg.SetExtraParam(map[string]interface{}{
		"version": "0x8001",
		"framed":  true,
	})

	return msg, nil
}

func (p *ThriftProtocol) Pack(ctx context.Context, msg message.IMessage) ([]byte, error) {
	// 简单透传
	return msg.GetData(), nil
}

func (p *ThriftProtocol) IsKeepAlive(ctx context.Context) bool {
	// Thrift 通常是长连接
	return true
}
