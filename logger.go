package wiresocks

import (
	"fmt"
	"log"
	"os"
)

type LogCallback interface {
	OnLog(level int, message string)
}

// A Logger provides logging for a Device.
// The functions are Printf-style functions.
// They must be safe for concurrent use.
// They do not require a trailing newline in the format.
// If nil, that level of logging will be silent.
type Logger struct {
	LogLevel int
	Verbosef func(format string, args ...any)
	Errorf   func(format string, args ...any)
	callback LogCallback
}

// Log levels for use with NewLogger.
const (
	LogLevelSilent = iota
	LogLevelError
	LogLevelVerbose
)

// DiscardLogf Function for use in Logger for discarding logged lines.
func DiscardLogf(format string, args ...any) {}

// NewLogger constructs a Logger that writes to stdout.
// It logs at the specified log level and above.
// It decorates log lines with the log level, date, time, and prepend.
func NewLogger(level int) *Logger {
	logger := &Logger{LogLevel: level, Verbosef: DiscardLogf, Errorf: DiscardLogf}
	logf := func(prefix string, logLevel int) func(string, ...any) {
		stdLogger := log.New(os.Stdout, prefix+": ", log.Ldate|log.Ltime)
		return func(format string, args ...any) {
			message := fmt.Sprintf(format, args...)
			stdLogger.Print(message)
			if logger.callback != nil {
				logger.callback.OnLog(logLevel, message)
			}
		}
	}
	if level >= LogLevelVerbose {
		logger.Verbosef = logf("DEBUG", LogLevelVerbose)
	}
	if level >= LogLevelError {
		logger.Errorf = logf("ERROR", LogLevelError)
	}
	return logger
}

// NewLoggerWithCallback constructs a Logger with callback support
func NewLoggerWithCallback(level int, callback LogCallback) *Logger {
	logger := NewLogger(level)
	logger.callback = callback
	return logger
}
