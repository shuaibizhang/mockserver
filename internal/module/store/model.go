package store

import "time"

// ModuleModel 对应数据库中的 module 表
type ModuleModel struct {
	ID                uint64    `ddb:"id" json:"id"`
	Name              string    `ddb:"name" json:"name"`
	DisfName          string    `ddb:"disf_name" json:"disf_name"`
	ServiceName       string    `ddb:"service_name" json:"service_name"`
	ChibiID           string    `ddb:"chibi_id" json:"chibi_id"`
	Protocol          int32     `ddb:"protocol" json:"protocol"`
	Status            int32     `ddb:"status" json:"status"`
	CreatedUser       string    `ddb:"created_user" json:"created_user"`
	UpdatedUser       string    `ddb:"updated_user" json:"updated_user"`
	CreatedTime       time.Time `ddb:"created_time" json:"created_time"`
	UpdatedTime       time.Time `ddb:"updated_time" json:"updated_time"`
	OdinName          string    `ddb:"odin_name" json:"odin_name"`
	Description       string    `ddb:"description" json:"description"`
	Port              int32     `ddb:"port" json:"port"`
	ThriftVersion     string    `ddb:"thrift_version" json:"thrift_version"`
	ThriftProtocol    int32     `ddb:"thrift_protocol" json:"thrift_protocol"`
	ThriftTransport   string    `ddb:"thrift_transport" json:"thrift_transport"`
	IncludeChibiIds   string    `ddb:"includeChibiIds" json:"includeChibiIds"`
	IncludeChibiIds2  string    `ddb:"include_chibiIds" json:"include_chibiIds"`
	IsInclude         int32     `ddb:"is_include" json:"is_include"`
	IncludeThriftName string    `ddb:"include_thriftname" json:"include_thriftname"`
}

// TableName 返回表名
func (m *ModuleModel) TableName() string {
	return "module"
}
