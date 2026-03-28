package store

import "time"

// DataTemplateModel 对应数据库中的 data_template 表
type DataTemplateModel struct {
	ID              uint64    `ddb:"id" json:"id"`
	Name            string    `ddb:"name" json:"name"`
	InterfaceID     int32     `ddb:"interface_id" json:"interface_id"`
	Data            string    `ddb:"data" json:"data"`
	Creator         string    `ddb:"creator" json:"creator"`
	CurrentOperator string    `ddb:"current_operator" json:"current_operator"`
	CreateTime      time.Time `ddb:"create_time" json:"create_time"`
	UpdateTime      time.Time `ddb:"update_time" json:"update_time"`
	Status          int32     `ddb:"status" json:"status"`
	Description     string    `ddb:"description" json:"description"`
}

// TableName 返回表名
func (m *DataTemplateModel) TableName() string {
	return "data_template"
}
