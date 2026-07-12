package ilog

import (
	"fmt"
	"io"
	"net"
	"os"
	"path"

	"git.kuainiujinke.com/ma/channel-service/pkg/icontext"
	"github.com/go-kratos/kratos/v2/log" // nolint
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var k8sJSONLogPath = "/var/log/app/%s"

type logger struct {
	*zap.SugaredLogger
}

func (l *logger) Close() error {
	return l.Sync()
}

type WrapLogger struct {
	io.Writer
	closer func() error
}

func (w *WrapLogger) Sync() error {
	return w.closer()
}

func NewLogger(id, name string, opts ...Option) (log.Logger, io.Closer) {
	o := &options{
		logPath: os.Getenv("LOG_PATH"),
	}
	for _, opt := range opts {
		opt(o)
	}

	var (
		logPath   = o.logPath
		_, k8sEnv = os.LookupEnv("KUBERNETES_SERVICE_HOST")
		writer    zapcore.WriteSyncer
	)

	if k8sEnv {
		logPath = fmt.Sprintf(k8sJSONLogPath, name)
	}

	if logPath == "" || o.console {
		writer = &WrapLogger{
			Writer: os.Stdout,
			closer: func() error {
				return nil
			},
		}
	} else {
		fileWriter := &lumberjack.Logger{
			Filename:  path.Join(logPath, fmt.Sprintf("%s-%s.log", name, getLocalIP())),
			MaxSize:   100,
			MaxAge:    7,
			LocalTime: true,
		}

		writer = &WrapLogger{
			Writer: fileWriter,
			closer: func() error {
				return fileWriter.Close()
			},
		}
	}

	conf := zap.NewProductionEncoderConfig()
	conf.EncodeTime = zapcore.ISO8601TimeEncoder
	conf.EncodeLevel = zapcore.CapitalLevelEncoder
	globalZapLog := zap.New(
		zapcore.NewCore(
			zapcore.NewJSONEncoder(conf),
			zapcore.AddSync(writer),
			o.level),
		zap.AddStacktrace(zap.ErrorLevel),
	)

	var (
		ll = &logger{
			SugaredLogger: globalZapLog.Sugar(),
		}
		kvs = append([]interface{}{
			"service_id", id,
			"service_name", name,
			"version", o.version,
			"trace_id", tracing.TraceID(),
			"span_id", tracing.SpanID(),
		}, icontext.LoggerValues()...)
	)
	helper := log.With(ll, kvs...)
	return helper, ll
}

func (l *logger) Log(level log.Level, keyvals ...interface{}) error {
	if len(keyvals) == 0 || len(keyvals)%2 != 0 {
		return nil
	}

	var (
		msg    string
		kvs    = make([]interface{}, 0, len(keyvals)/2)
		filter = make(map[string]struct{}, len(keyvals)/2)
	)

	for i := 0; i < len(keyvals); i += 2 {
		var (
			key   = fmt.Sprint(keyvals[i])
			value = fmt.Sprint(keyvals[i+1])
		)

		if value == "" {
			continue
		}

		if key == log.DefaultMessageKey {
			msg = value
			continue
		}

		if _, ok := filter[key]; ok {
			continue
		}
		filter[key] = struct{}{}
		kvs = append(kvs, zap.Any(key, value))
	}

	switch level {
	case log.LevelDebug:
		l.Debugw(msg, kvs...)
	case log.LevelInfo:
		l.Infow(msg, kvs...)
	case log.LevelWarn:
		l.Warnw(msg, kvs...)
	case log.LevelError:
		l.Errorw(msg, kvs...)
	case log.LevelFatal:
		l.Fatalw(msg, kvs...)
	}
	return nil
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return uuid.New().String()
	}

	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
			if ipNet.IP.To4() != nil {
				return ipNet.IP.String()
			}
		}
	}

	return uuid.New().String()
}
