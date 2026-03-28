package message

import "net/http"

// IMessage 消息接口
type IMessage interface {
	// 获取消息ID，正常来说，msgID区分消息类型，例如http消息就给http router处理
	// 但这里是mock server，如果是mock流量，就mock router处理。如果是http，mock link router处理
	GetMsgID() uint32
	// 获取消息长度
	GetDataLen() uint32
	// 获取消息内容
	GetData() []byte

	// 设置消息ID
	SetMsgID(uint32)
	// 设置消息内容
	SetData([]byte)
	// 设置消息长度
	SetDataLen(uint32)

	// 归一化协议字段获取/设置
	GetHeader() map[string]string
	SetHeader(map[string]string)
	GetQuery() string
	SetQuery(string)
	GetUrl() string
	SetUrl(string)
	GetCallee() string
	SetCallee(string)
	GetCalleeFunc() string
	SetCalleeFunc(string)
	GetCaller() string
	SetCaller(string)
	GetCallerFunc() string
	SetCallerFunc(string)
	GetExtraParam() map[string]interface{}
	SetExtraParam(map[string]interface{})

	// NewResponse 根据当前请求消息类型，创建一个空的响应消息对象
	NewResponse() IMessage
}

// Message 消息结构体 (通用 TCP/Zinx/Thrift)
type Message struct {
	ID     uint32 // 消息ID
	Length uint32 // 消息长度
	Data   []byte // 消息内容

	// 归一化字段
	Header     map[string]string
	Query      string
	Url        string
	Callee     string
	CalleeFunc string
	Caller     string
	CallerFunc string
	ExtraParam map[string]interface{}
}

// NewMsgPackage 创建一个Message消息包
func NewMsgPackage(id uint32, data []byte) *Message {
	return &Message{
		ID:     id,
		Length: uint32(len(data)),
		Data:   data,
	}
}

// GetMsgID 获取消息ID
func (m *Message) GetMsgID() uint32 {
	return m.ID
}

// GetDataLen 获取消息长度
func (m *Message) GetDataLen() uint32 {
	return m.Length
}

// GetData 获取消息内容
func (m *Message) GetData() []byte {
	return m.Data
}

// SetMsgID 设置消息ID
func (m *Message) SetMsgID(id uint32) {
	m.ID = id
}

// SetData 设置消息内容
func (m *Message) SetData(data []byte) {
	m.Data = data
}

// SetDataLen 设置消息长度
func (m *Message) SetDataLen(len uint32) {
	m.Length = len
}

// 归一化字段实现 (Message)
func (m *Message) GetHeader() map[string]string           { return m.Header }
func (m *Message) SetHeader(h map[string]string)          { m.Header = h }
func (m *Message) GetQuery() string                       { return m.Query }
func (m *Message) SetQuery(q string)                      { m.Query = q }
func (m *Message) GetUrl() string                         { return m.Url }
func (m *Message) SetUrl(u string)                        { m.Url = u }
func (m *Message) GetCallee() string                      { return m.Callee }
func (m *Message) SetCallee(c string)                     { m.Callee = c }
func (m *Message) GetCalleeFunc() string                  { return m.CalleeFunc }
func (m *Message) SetCalleeFunc(f string)                 { m.CalleeFunc = f }
func (m *Message) GetCaller() string                      { return m.Caller }
func (m *Message) SetCaller(c string)                     { m.Caller = c }
func (m *Message) GetCallerFunc() string                  { return m.CallerFunc }
func (m *Message) SetCallerFunc(f string)                 { m.CallerFunc = f }
func (m *Message) GetExtraParam() map[string]interface{}  { return m.ExtraParam }
func (m *Message) SetExtraParam(p map[string]interface{}) { m.ExtraParam = p }

// NewResponse 实现 Message 的响应生成逻辑
func (m *Message) NewResponse() IMessage {
	return &Message{
		ID: m.ID, // 原样返回 ID (或根据协议规范修改)
	}
}

// HttpMessage HTTP 消息结构体
type HttpMessage struct {
	Request    *http.Request
	Body       []byte
	StatusCode int
	Headers    map[string]string

	// 归一化字段 (镜像 http.Request)
	Query      string
	Url        string
	Callee     string
	CalleeFunc string
	Caller     string
	CallerFunc string
	ExtraParam map[string]interface{}
}

// GetMsgID 获取消息ID
func (m *HttpMessage) GetMsgID() uint32 {
	return MsgID_HTTP
}

// GetDataLen 获取消息长度
func (m *HttpMessage) GetDataLen() uint32 {
	return uint32(len(m.Body))
}

// GetData 获取消息内容
func (m *HttpMessage) GetData() []byte {
	return m.Body
}

// SetMsgID 设置消息ID
func (m *HttpMessage) SetMsgID(id uint32) {
	// No-op
}

// SetData 设置消息内容
func (m *HttpMessage) SetData(data []byte) {
	m.Body = data
}

// SetDataLen 设置消息长度
func (m *HttpMessage) SetDataLen(len uint32) {
	// No-op
}

// 归一化字段实现 (HttpMessage)
func (m *HttpMessage) GetHeader() map[string]string {
	if m.Headers != nil {
		return m.Headers
	}
	res := make(map[string]string)
	if m.Request != nil {
		for k, v := range m.Request.Header {
			if len(v) > 0 {
				res[k] = v[0]
			}
		}
	}
	return res
}
func (m *HttpMessage) SetHeader(h map[string]string)          { m.Headers = h }
func (m *HttpMessage) GetQuery() string                       { return m.Query }
func (m *HttpMessage) SetQuery(q string)                      { m.Query = q }
func (m *HttpMessage) GetUrl() string                         { return m.Url }
func (m *HttpMessage) SetUrl(u string)                        { m.Url = u }
func (m *HttpMessage) GetCallee() string                      { return m.Callee }
func (m *HttpMessage) SetCallee(c string)                     { m.Callee = c }
func (m *HttpMessage) GetCalleeFunc() string                  { return m.CalleeFunc }
func (m *HttpMessage) SetCalleeFunc(f string)                 { m.CalleeFunc = f }
func (m *HttpMessage) GetCaller() string                      { return m.Caller }
func (m *HttpMessage) SetCaller(c string)                     { m.Caller = c }
func (m *HttpMessage) GetCallerFunc() string                  { return m.CallerFunc }
func (m *HttpMessage) SetCallerFunc(f string)                 { m.CallerFunc = f }
func (m *HttpMessage) GetExtraParam() map[string]interface{}  { return m.ExtraParam }
func (m *HttpMessage) SetExtraParam(p map[string]interface{}) { m.ExtraParam = p }

// NewResponse 实现 HttpMessage 的响应生成逻辑
func (m *HttpMessage) NewResponse() IMessage {
	return &HttpMessage{
		StatusCode: 200,
		Headers:    make(map[string]string),
	}
}
