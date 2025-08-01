package logger

import (
	"log"
	"os"
	"ssh-portfolio/internal/config"
)

// Logger interface for application logging
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// AppLogger implements the Logger interface
type AppLogger struct {
	infoLog  *log.Logger
	errorLog *log.Logger
	debugLog *log.Logger
	warnLog  *log.Logger
	debug    bool
}

// NewLogger creates a new application logger
func NewLogger(cfg *config.Config) *AppLogger {
	return &AppLogger{
		infoLog:  log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile),
		errorLog: log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile),
		debugLog: log.New(os.Stdout, "DEBUG: ", log.Ldate|log.Ltime|log.Lshortfile),
		warnLog:  log.New(os.Stdout, "WARN: ", log.Ldate|log.Ltime|log.Lshortfile),
		debug:    cfg.App.Debug,
	}
}

// Info logs an info message
func (l *AppLogger) Info(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.infoLog.Printf(msg, args...)
	} else {
		l.infoLog.Print(msg)
	}
}

// Error logs an error message
func (l *AppLogger) Error(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.errorLog.Printf(msg, args...)
	} else {
		l.errorLog.Print(msg)
	}
}

// Debug logs a debug message (only if debug mode is enabled)
func (l *AppLogger) Debug(msg string, args ...interface{}) {
	if !l.debug {
		return
	}
	if len(args) > 0 {
		l.debugLog.Printf(msg, args...)
	} else {
		l.debugLog.Print(msg)
	}
}

// Warn logs a warning message
func (l *AppLogger) Warn(msg string, args ...interface{}) {
	if len(args) > 0 {
		l.warnLog.Printf(msg, args...)
	} else {
		l.warnLog.Print(msg)
	}
}