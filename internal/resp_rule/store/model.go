package store

import "time"

const (
	RespRuleTypeJson = iota
	RespRuleTypePython
	RespRuleTypeShell
	RespRuleTypeMockJS
)

// RespRuleModel 对应数据库中的 resp_rule 表
type RespRuleModel struct {
	ID          uint64    `ddb:"id" json:"id"`
	ModuleID    int32     `ddb:"module_id" json:"module_id"`
	InterfaceID int32     `ddb:"interface_id" json:"interface_id"`
	StatusCode  int32     `ddb:"status_code" json:"status_code"`
	Delay       int32     `ddb:"delay" json:"delay"`
	Resp        string    `ddb:"resp" json:"resp"`
	CreatedUser string    `ddb:"created_user" json:"created_user"`
	UpdatedUser string    `ddb:"updated_user" json:"updated_user"`
	CreatedTime time.Time `ddb:"created_time" json:"created_time"`
	UpdatedTime time.Time `ddb:"updated_time" json:"updated_time"`
	Status      int32     `ddb:"status" json:"status"`
	Name        string    `ddb:"name" json:"name"`
	IsSend      *int32    `ddb:"is_send" json:"is_send"`
	Type        int32     `ddb:"type" json:"type"`
}

// TableName 返回表名
func (m *RespRuleModel) TableName() string {
	return "resp_rule"
}
