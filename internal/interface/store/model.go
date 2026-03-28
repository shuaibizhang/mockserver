package store

import "time"

// InterfaceModel 对应数据库中的 interface 表
type InterfaceModel struct {
	ID          uint64    `ddb:"id" json:"id"`
	URL         string    `ddb:"url" json:"url"`
	Method      string    `ddb:"method" json:"method"`
	Name        string    `ddb:"name" json:"name"`
	ModuleID    int32     `ddb:"module_id" json:"module_id"`
	Headers     string    `ddb:"headers" json:"headers"`
	Status      int32     `ddb:"status" json:"status"`
	CreatedUser string    `ddb:"created_user" json:"created_user"`
	UpdatedUser string    `ddb:"updated_user" json:"updated_user"`
	CreatedTime time.Time `ddb:"created_time" json:"created_time"`
	UpdatedTime time.Time `ddb:"updated_time" json:"updated_time"`
	Request     string    `ddb:"request" json:"request"`
	Response    string    `ddb:"response" json:"response"`
	Trace       string    `ddb:"trace" json:"trace"`
	Caller      string    `ddb:"caller" json:"caller"`
	Spand       string    `ddb:"spand" json:"spand"`
}

// TableName 返回表名
func (m *InterfaceModel) TableName() string {
	return "interface"
}
