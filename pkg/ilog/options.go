package ilog

import "go.uber.org/zap/zapcore"

type options struct {
	console bool
	level   zapcore.Level
	version string
	logPath string
}

type Option func(o *options)

func WithConsole() Option {
	return func(o *options) {
		o.console = true
	}
}

func WithLogLevel(level zapcore.Level) Option {
	return func(o *options) {
		o.level = level
	}
}

func WithVersion(version string) Option {
	return func(o *options) {
		o.version = version
	}
}

func WithLogPath(logPath string) Option {
	return func(o *options) {
		o.logPath = logPath
	}
}
