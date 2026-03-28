package trace

type traceKey struct{}

var TraceCtx = traceKey{}

type TraceCtxInfo struct {
	TraceId string
}

func (t *TraceCtxInfo) GetTraceId() string {
	if t == nil {
		return ""
	}
	return t.TraceId
}
