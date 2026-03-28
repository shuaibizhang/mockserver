package proto

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/shuaibizhang/mockserver/internal/server/message"
	"github.com/shuaibizhang/mockserver/internal/server/utils"
)

func init() {
	RegisterProtocol("zinx", NewZinxProtocol())
}

// 封包、拆包模块，直接面向tcp连接中的数据流，用于处理tcp粘包问题
type IDataPack interface {
	// 获取包头长度方法
	GetHeadLen() uint32
	// Pack 封包方法
	Pack(msg message.IMessage) ([]byte, error)
	// Unpack 拆包方法
	Unpack([]byte) (message.IMessage, error)
}

type DataPack struct {
	MaxMsgLen uint32
}

func NewDataPack(maxMsgLen uint32) *DataPack {
	return &DataPack{
		MaxMsgLen: maxMsgLen,
	}
}

func (dp *DataPack) GetHeadLen() uint32 {
	// 前4个字节为消息长度，后4个字节为消息id，再后为消息内容
	return 8
}

// tcp粘包处理，head: 4个字节为消息长度，后4个字节为消息id，body:为消息内容
func (dp *DataPack) Pack(msg message.IMessage) ([]byte, error) {
	msgLen := msg.GetDataLen()
	msgId := msg.GetMsgID()
	content := msg.GetData()

	// 创建一个字节缓冲区
	dataBuf := bytes.NewBuffer([]byte{})

	// 写入消息长度，二进制写入，小端模式
	err := binary.Write(dataBuf, binary.LittleEndian, msgLen)
	if err != nil {
		return nil, err
	}
	err = binary.Write(dataBuf, binary.LittleEndian, msgId)
	if err != nil {
		return nil, err
	}
	err = binary.Write(dataBuf, binary.LittleEndian, content)
	if err != nil {
		return nil, err
	}

	return dataBuf.Bytes(), nil
}

func (dp *DataPack) Unpack(data []byte) (message.IMessage, error) {
	dataBuf := bytes.NewReader(data)

	// 只解压head信息，得到headLen和msgID
	msg := &message.Message{}
	err := binary.Read(dataBuf, binary.LittleEndian, &msg.Length)
	if err != nil {
		return nil, err
	}
	err = binary.Read(dataBuf, binary.LittleEndian, &msg.ID)
	if err != nil {
		return nil, err
	}

	// 判断消息长度是否超出限制
	if dp.MaxMsgLen > 0 && msg.Length > dp.MaxMsgLen {
		return nil, errors.New("msg length is too long")
	}

	return msg, nil
}

// ---------------- Zinx Protocol (LTV) ----------------

type ZinxProtocol struct {
	dp IDataPack
}

func NewZinxProtocol() *ZinxProtocol {
	return &ZinxProtocol{
		dp: NewDataPack(0),
	}
}

func (p *ZinxProtocol) Hit(ctx context.Context, reader *bufio.Reader) error {
	// zinx protocol
	return nil
}

func (p *ZinxProtocol) Unpack(ctx context.Context, reader *bufio.Reader, maxMsgLen uint32) (message.IMessage, error) {
	// 1. 读取 8 字节头部 (4字节长度 + 4字节ID)
	headBytes, err := utils.ReadN(ctx, reader, 8)
	if err != nil {
		return nil, err
	}

	// 2. 解析头部
	// 设置最大消息长度限制
	if dp, ok := p.dp.(*DataPack); ok {
		dp.MaxMsgLen = maxMsgLen
	}
	msg, err := p.dp.Unpack(headBytes)
	if err != nil {
		return nil, err
	}

	// 3. 读取 Body
	if msg.GetDataLen() > 0 {
		body, err := utils.ReadN(ctx, reader, int(msg.GetDataLen()))
		if err != nil {
			return nil, err
		}
		msg.SetData(body)
	}

	// 归一化处理 (基于二进制协议的简单映射)
	// 对于二进制协议，Callee/Caller 等信息可能包含在 Body 中，这里先做基础填充
	msg.SetUrl(fmt.Sprintf("zinx://msgid/%d", msg.GetMsgID()))
	msg.SetCalleeFunc(fmt.Sprintf("MsgID_%d", msg.GetMsgID()))

	return msg, nil
}

func (p *ZinxProtocol) Pack(ctx context.Context, msg message.IMessage) ([]byte, error) {
	dp := NewDataPack(0) // Pack doesn't need maxMsgLen
	return dp.Pack(msg)
}

func (p *ZinxProtocol) IsKeepAlive(ctx context.Context) bool {
	return true
}
