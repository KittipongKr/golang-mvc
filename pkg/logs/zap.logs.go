package logs

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var zaplogs *zap.Logger
var err error

func Launch() {
	zapconfig := zap.NewDevelopmentConfig()
	zapconfig.EncoderConfig.TimeKey = "timestamp"
	zapconfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapconfig.EncoderConfig.StacktraceKey = ""
	zaplogs, err = zapconfig.Build(zap.AddCallerSkip(1))
	if err != nil {
		panic(err)
	}
}
func Info(message string, felids ...zap.Field) {
	zaplogs.Info(message, felids...)
}
func Dubug(message string, felids ...zap.Field) {
	zaplogs.Debug(message, felids...)
}
func Error(message interface{}, felids ...zap.Field) {
	switch err := message.(type) {
	case error:
		zaplogs.Error(err.Error(), felids...)
	case string:
		zaplogs.Error(err, felids...)
	}
}
func Warning(message string, felids ...zap.Field) {
	zaplogs.Warn(message, felids...)
}
func Panic(message string, felids ...zap.Field) {
	zaplogs.Panic(message, felids...)
}
