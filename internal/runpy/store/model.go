package store

import "time"

type ExecutionLogModel struct {
	ID           uint64    `ddb:"id"`
	ExecutionID  string    `ddb:"execution_id"`
	ScriptMD5    string    `ddb:"script_md5"`
	ReqData      string    `ddb:"req_data"`
	RespTemplate string    `ddb:"resp_template"`
	CreatedTime  time.Time `ddb:"created_time"`
}

func (m *ExecutionLogModel) TableName() string {
	return "runpy_execution_log"
}
