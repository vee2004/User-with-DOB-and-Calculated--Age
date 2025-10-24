package logger

import (
    "go.uber.org/zap"
)

// NewLogger returns a production zap logger with sugar
func NewLogger() (*zap.Logger, error) {
    cfg := zap.NewProductionConfig()
    cfg.Encoding = "json"
    return cfg.Build()
}
