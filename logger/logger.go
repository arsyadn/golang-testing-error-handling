package logger

import (
	"fmt"
	"time"
)

type Logger interface {
	Error(message string, details map[string]interface{})
}

type SimpleLogger struct{}

func NewLogger() *SimpleLogger {
	return &SimpleLogger{}
}

func (l *SimpleLogger) Error(message string, details map[string]interface{}) {
	fmt.Printf("[%s] ERROR: %s - %v\n", time.Now().Format(time.RFC3339), message, details)
}
