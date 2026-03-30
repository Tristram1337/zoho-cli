package logging

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"zoho-cli/internal/config"
)

var (
	logger  *log.Logger
	logFile *os.File
)

// Init sets up file logging. Logs go to ~/.config/zoho-cli/zoho-cli.log
func Init() error {
	dir, err := config.ConfigDir()
	if err != nil {
		return err
	}

	path := filepath.Join(dir, "zoho-cli.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return fmt.Errorf("cannot open log file: %w", err)
	}

	logFile = f
	logger = log.New(f, "", 0)
	Info("=== zoho-cli started ===")
	return nil
}

// Close flushes and closes the log file.
func Close() {
	if logFile != nil {
		logFile.Close()
	}
}

func write(level, msg string) {
	if logger == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	logger.Printf("[%s] %s  %s", ts, level, msg)
}

// Info logs an informational message.
func Info(msg string) {
	write("INFO", msg)
}

// Infof logs a formatted informational message.
func Infof(format string, args ...interface{}) {
	write("INFO", fmt.Sprintf(format, args...))
}

// Error logs an error message.
func Error(msg string) {
	write("ERROR", msg)
}

// Errorf logs a formatted error message.
func Errorf(format string, args ...interface{}) {
	write("ERROR", fmt.Sprintf(format, args...))
}

// Debug logs a debug message.
func Debug(msg string) {
	write("DEBUG", msg)
}

// Debugf logs a formatted debug message.
func Debugf(format string, args ...interface{}) {
	write("DEBUG", fmt.Sprintf(format, args...))
}

// Writer returns the log file as an io.Writer (for http tracing etc.)
func Writer() io.Writer {
	if logFile != nil {
		return logFile
	}
	return io.Discard
}
