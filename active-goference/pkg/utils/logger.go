package utils

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Logger wraps the standard log package with additional functionality
type Logger struct {
	*log.Logger
	mainLogFile   *os.File
	errorLogFile  *os.File
	debugLogFile  *os.File
	timingLogFile *os.File
}

// NewLogger creates a logger in the standard output/logs directory.
func NewLogger() (*Logger, error) {
	return NewLoggerAt("output/logs")
}

// NewLoggerAt creates a logger in outputDir.
func NewLoggerAt(outputDir string) (*Logger, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}

	timestamp := time.Now().Format("2006-01-02_15-04-05")
	openFile := func(role string) (*os.File, error) {
		name := fmt.Sprintf("%s_%s.log", role, timestamp)
		file, err := os.OpenFile(
			filepath.Join(outputDir, name),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("open %s log: %w", role, err)
		}
		return file, nil
	}

	mainLogFile, err := openFile("active-goference")
	if err != nil {
		return nil, err
	}
	errorLogFile, err := openFile("errors")
	if err != nil {
		mainLogFile.Close()
		return nil, err
	}
	debugLogFile, err := openFile("debug")
	if err != nil {
		mainLogFile.Close()
		errorLogFile.Close()
		return nil, err
	}
	timingLogFile, err := openFile("timing")
	if err != nil {
		mainLogFile.Close()
		errorLogFile.Close()
		debugLogFile.Close()
		return nil, err
	}

	multiWriter := io.MultiWriter(mainLogFile, os.Stdout)
	logger := log.New(multiWriter, "ACTIVE-GOFERENCE: ", log.LstdFlags|log.Lshortfile)

	return &Logger{
		Logger:        logger,
		mainLogFile:   mainLogFile,
		errorLogFile:  errorLogFile,
		debugLogFile:  debugLogFile,
		timingLogFile: timingLogFile,
	}, nil
}

// Info logs an info message
func (l *Logger) Info(args ...interface{}) {
	l.Logger.SetPrefix("INFO: ")
	l.Logger.Println(args...)
}

// Error logs an error message
func (l *Logger) Error(args ...interface{}) {
	l.Logger.SetPrefix("ERROR: ")
	l.Logger.Println(args...)

	// Also write to error log file
	errorLogger := log.New(l.errorLogFile, "ERROR: ", log.LstdFlags|log.Lshortfile)
	errorLogger.Println(args...)
}

// Debug logs a debug message
func (l *Logger) Debug(args ...interface{}) {
	l.Logger.SetPrefix("DEBUG: ")
	l.Logger.Println(args...)

	// Also write to debug log file
	debugLogger := log.New(l.debugLogFile, "DEBUG: ", log.LstdFlags|log.Lshortfile)
	debugLogger.Println(args...)
}

// Warn logs a warning message
func (l *Logger) Warn(args ...interface{}) {
	l.Logger.SetPrefix("WARN: ")
	l.Logger.Println(args...)

	// Also write to error log file
	errorLogger := log.New(l.errorLogFile, "WARN: ", log.LstdFlags|log.Lshortfile)
	errorLogger.Println(args...)
}

// Timing logs the duration of an operation
func (l *Logger) Timing(operation string, start time.Time) {
	duration := time.Since(start)
	l.Info(operation, "completed in", duration)

	// Also write to timing log file
	timingLogger := log.New(l.timingLogFile, "TIMING: ", log.LstdFlags|log.Lshortfile)
	timingLogger.Println(fmt.Sprintf("%s completed in %v", operation, duration))
}

// Trace logs detailed trace information
func (l *Logger) Trace(args ...interface{}) {
	// Create a new slice with "TRACE:" prepended
	traceArgs := append([]interface{}{"TRACE:"}, args...)
	l.Debug(traceArgs...)
}

// Close closes all log files.
func (l *Logger) Close() error {
	return errors.Join(
		l.mainLogFile.Close(),
		l.errorLogFile.Close(),
		l.debugLogFile.Close(),
		l.timingLogFile.Close(),
	)
}
