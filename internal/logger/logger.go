package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log is the global zap logger instance used across the application.
// Use Log.Info(), Log.Error(), Log.Warn(), Log.Debug() for structured logging.
var Log *zap.Logger

// Init initializes the global zap logger.
// - In "production" mode: JSON output, InfoLevel, optimized for performance.
// - In other modes (default): Console output with color, DebugLevel, human-friendly.
//
// Call defer logger.Sync() in main() to flush any buffered log entries.
func Init() {
	var err error

	env := os.Getenv("APP_ENV")

	if env == "production" {
		// Production config: JSON format, info level, caller info, stacktrace on error
		config := zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		config.EncoderConfig.StacktraceKey = "stacktrace"

		Log, err = config.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	} else {
		// Development config: Console format with colors, debug level
		config := zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

		Log, err = config.Build(zap.AddCaller())
	}

	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}

	Log.Info("Logger initialized",
		zap.String("environment", env),
	)
}

// Sync flushes any buffered log entries. Call this in main() with defer.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
