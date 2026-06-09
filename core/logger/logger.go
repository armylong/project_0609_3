package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	level  string
	logger *log.Logger
}

func NewLogger(level string) *Logger {
	return &Logger{
		level:  level,
		logger: log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	if l.level != "debug" && l.level != "info" {
		return
	}
	l.log("INFO", format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	if l.level == "error" {
		return
	}
	l.log("WARN", format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log("ERROR", format, args...)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level != "debug" {
		return
	}
	l.log("DEBUG", format, args...)
}

func (l *Logger) log(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	l.logger.Printf(`{"time":"%s","level":"%s","msg":"%s"}`, time.Now().Format(time.RFC3339), level, msg)
}
