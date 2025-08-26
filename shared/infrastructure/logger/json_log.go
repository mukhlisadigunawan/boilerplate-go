package logger

import (
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/gogen"
	"context"
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger
var Sugar *zap.SugaredLogger

type Mode string

const (
	Development Mode = "development"
	Production  Mode = "production"
)

func NewSimpleJSONLogger(appData gogen.ApplicationData, cfg *config.Config) Logger {
	// Initialize logger based on debug mode and logging level from config
	loggingLevel := 0
	if cfg.AppMode == "dev" {
		InitLogger(loggingLevel, Development)
		fmt.Println("Service RUN on DEBUG mode. Port: " + cfg.Servers[appData.AppName].Address)
	} else {
		loggingLevel = 1 // Set to Info level for production
		InitLogger(loggingLevel, Production)
	}

	// Log service startup
	Info("Service starting...",
		String("port", cfg.Servers[appData.AppName].Address),
		String("mode", cfg.AppMode),
		Int("logging_level", loggingLevel),
	)
	return &zapLogger{AppData: appData}
}

type zapLogger struct {
	AppData gogen.ApplicationData
}

func (l zapLogger) Info(ctx context.Context, message string, fields ...zap.Field) {
	fields = append(fields, zap.String("trace_id", GetTraceID(ctx)))

	Log.Info(message, fields...)
}
func (l zapLogger) Error(ctx context.Context, message string, Err error, fields ...zap.Field) {

	fields = append(fields, zap.String("trace_id", GetTraceID(ctx)))
	fields = append(fields, zap.Error(Err))
	Log.Error(message, fields...)
}
func (l zapLogger) Debug(ctx context.Context, message string, fields ...zap.Field) {
	fields = append(fields, zap.String("trace_id", GetTraceID(ctx)))
	Log.Debug(message, fields...)
}
func (l zapLogger) Any(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}

// func (l zapLogger) Info(ctx context.Context, message string, args ...any) {

// 	messageWithArgs := fmt.Sprintf(message, args...)
// 	l.printLog(ctx, "INFO", messageWithArgs)
// }

// func (l zapLogger) Error(ctx context.Context, message string, args ...any) {
// 	Sugar.Errorf(message, args...)
// 	messageWithArgs := fmt.Sprintf(message, args...)
// 	l.printLog(ctx, "ERROR", messageWithArgs)
// }

// func (l zapLogger) printLog(ctx context.Context, flag string, data any) {
// 	traceID := GetTraceID(ctx)
// 	fmt.Printf("%-5s %s %-60v %s\n", flag, traceID, data, getFileLocationInfo(3))
// 	// fmt.Println(newJSONLogModel(&l, flag, getFileLocationInfo(3), data, traceID))
// }

func InitLogger(loggingLevel int, mode Mode) *zap.Logger {
	var config zap.Config

	if mode == Development {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		config = zap.NewProductionConfig()
		config.EncoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
	}
	// Configure encoder
	config.EncoderConfig.TimeKey = "time"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.EncodeDuration = zapcore.SecondsDurationEncoder
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	// Set logging level
	config.Level = zap.NewAtomicLevelAt(setLogLevelFromInt(loggingLevel))

	// Create logger
	var err error
	Log, err = config.Build(zap.AddCaller(), zap.AddCallerSkip(1))
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}

	return Log
}

func setLogLevelFromInt(levelInt int) zapcore.Level {
	switch levelInt {
	case 0:
		return zapcore.DebugLevel
	case 1:
		return zapcore.InfoLevel
	case 2:
		return zapcore.WarnLevel
	case 3:
		return zapcore.ErrorLevel
	case 4:
		return zapcore.FatalLevel
	case 5:
		return zapcore.PanicLevel
	default:
		return zapcore.InfoLevel
	}
}

// Helper functions for different log levels

func Debug(msg string, fields ...zap.Field) {
	Log.Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

func Error(msg string, err error, fields ...zap.Field) {
	allFields := append(fields, zap.Error(err))
	Log.Error(msg, allFields...)
}

func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}

// Helper functions for creating fields
func String(key, value string) zap.Field {
	return zap.String(key, value)
}

func Int(key string, value int) zap.Field {
	return zap.Int(key, value)
}

func Int64(key string, value int64) zap.Field {
	return zap.Int64(key, value)
}

func Float64(key string, value float64) zap.Field {
	return zap.Float64(key, value)
}

func Bool(key string, value bool) zap.Field {
	return zap.Bool(key, value)
}

func Any(key string, value interface{}) zap.Field {
	return zap.Any(key, value)
}
