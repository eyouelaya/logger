/*
Package pocketlog exposes an API to log your work.

First, instantiate a logger with pocketlog.New, and giving it a
threshold level.
Messages of lesser criticality won't be logged.

Sharing the logger is the responsibility of the caller.

The logger can be called to log messages on three levels:
  - Debug: mostly used to debug code, follow step-by-step processes
  - Info: valuable messages providing insights to the milestones of a process
  - Error: error messages to understand what went wrong
*/

package pocketlog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// Logger is used to log information
type Logger struct {
	threshold Level
	output    io.Writer
}

// New returns you a logger, ready to log at the required threshold
// the default output is stdOut
func New(threshold Level, opts ...Option) *Logger {

	lgr := &Logger{threshold: threshold, output: os.Stdout}
	for _, configFunc := range opts {
		configFunc(lgr)
	}
	return lgr
}

func (l *Logger) Debugf(format string, args ...any) {
	if l.threshold > LevelDebug {
		return
	}
	l.logf(LevelDebug, format, args...)

}

func (l *Logger) Infof(format string, args ...any) {
	if l.threshold > LevelInfo {
		return
	}
	l.logf(LevelInfo, format, args...)
}

func (l *Logger) Errorf(format string, args ...any) {
	if l.threshold > LevelError {
		return
	}
	l.logf(LevelError, format, args...)

}

func (l *Logger) logf(level Level, format string, args ...any) {
	if l.output == nil {
		l.output = os.Stdout
	}
	msg := fmt.Sprintf(format, args...)

	//structured entry

	entry := struct {
		Level   string `json:"level"`
		Time    string `json:"time"`
		Message string `json:"message"`
	}{
		Level:   levelString(level),
		Time:    time.Now().Format(time.RFC3339),
		Message: msg,
	}

	b, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(l.output, "%s %s\n", levelString(level), msg)
		return
	}

	// write JSON line with newline
	b = append(b, '\n')
	_, _ = l.output.Write(b)
}

// helper to convert Level to human-readable string
func levelString(l Level) string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelInfo:
		return "info"
	case LevelError:
		return "error"
	default:
		return "unknown"
	}
}
