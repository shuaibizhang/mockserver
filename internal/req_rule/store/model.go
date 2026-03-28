package store

import "time"

// ReqRuleModel 对应数据库中的 req_rule 表
type ReqRuleModel struct {
	ID          uint64    `ddb:"id" json:"id"`
	ModuleID    int32     `ddb:"module_id" json:"module_id"`
	InterfaceID int32     `ddb:"interface_id" json:"interface_id"`
	Name        string    `ddb:"name" json:"name"`
	RuleDetails string    `ddb:"rule_details" json:"rule_details"`
	Status      int32     `ddb:"status" json:"status"`
	CreatedUser string    `ddb:"created_user" json:"created_user"`
	UpdatedUser string    `ddb:"updated_user" json:"updated_user"`
	CreatedTime time.Time `ddb:"created_time" json:"created_time"`
	UpdatedTime time.Time `ddb:"updated_time" json:"updated_time"`
	RespID      int32     `ddb:"resp_id" json:"resp_id"`
	TemplateID  int32     `ddb:"template_id" json:"template_id"`
}

// TableName 返回表名
func (m *ReqRuleModel) TableName() string {
	return "req_rule"
}
