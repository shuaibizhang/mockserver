package log

import "context"

// Logger 接口定义
type Logger interface {
	Debug(tag string, args ...interface{})
	Debugf(ctx context.Context, tag string, format string, args ...interface{})
	Info(tag string, args ...interface{})
	Infof(ctx context.Context, tag string, format string, args ...interface{})
	Warn(tag string, args ...interface{})
	Warnf(ctx context.Context, tag string, format string, args ...interface{})
	Error(tag string, args ...interface{})
	Errorf(ctx context.Context, tag string, format string, args ...interface{})
	// With 允许创建一个带有预设字段的新 Logger
	With(keysAndValues ...interface{}) Logger
	// Sync 刷新缓冲区
	Sync() error
	// RedirectStdLog 重定向标准库 log 的输出到当前 logger
	RedirectStdLog() func()
}

// ZLog 全局默认 Logger
var ZLog Logger = &dummyLogger{}

type dummyLogger struct{}

func (d *dummyLogger) Debug(tag string, args ...interface{})                                      {}
func (d *dummyLogger) Debugf(ctx context.Context, tag string, format string, args ...interface{}) {}
func (d *dummyLogger) Info(tag string, args ...interface{})                                       {}
func (d *dummyLogger) Infof(ctx context.Context, tag string, format string, args ...interface{})  {}
func (d *dummyLogger) Warn(tag string, args ...interface{})                                       {}
func (d *dummyLogger) Warnf(ctx context.Context, tag string, format string, args ...interface{})  {}
func (d *dummyLogger) Error(tag string, args ...interface{})                                      {}
func (d *dummyLogger) Errorf(ctx context.Context, tag string, format string, args ...interface{}) {}
func (d *dummyLogger) With(keysAndValues ...interface{}) Logger                                   { return d }
func (d *dummyLogger) Sync() error                                                                { return nil }
func (d *dummyLogger) RedirectStdLog() func()                                                     { return func() {} }
