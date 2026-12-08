
package logger

import (
    "os"
    "strings"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func CreateLogger() *zap.Logger {
    encoderCfg := zap.NewProductionEncoderConfig()

    encoderCfg.TimeKey = "timestamp"
    encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

    config := zap.Config{
        Level:             zap.NewAtomicLevelAt(getLogLevelFromEnv()),
        Development:       false,
        DisableCaller:     false,
        DisableStacktrace: false,
        Sampling:          nil,
        Encoding:          "json",
        EncoderConfig:     encoderCfg,

        OutputPaths: []string{
            "stdout",
        },

        ErrorOutputPaths: []string{
            "stderr",
        },

        InitialFields: map[string]any{
            "pid": os.Getpid(),
            "env": os.Getenv("APP_ENV"),
        },
    }

    return zap.Must(config.Build())
}

func getLogLevelFromEnv() zapcore.Level {
    levelStr := strings.ToLower(
        strings.TrimSpace(os.Getenv("LOG_LEVEL")),
    )

    switch levelStr {
    case "debug":
        return zap.DebugLevel
    case "info":
        return zap.InfoLevel
    case "warn":
        return zap.WarnLevel
    case "error":
        return zap.ErrorLevel
    case "dpanic":
        return zap.DPanicLevel
    case "panic":
        return zap.PanicLevel
    case "fatal":
        return zap.FatalLevel
    default:
        return zap.InfoLevel
    }
}
