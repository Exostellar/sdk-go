package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"

	core_errors "gitlab.com/l3178/sdk-go/core/errors"
)

type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

var (
	logger       *log.Logger
	requestID    string
	currentLevel = INFO
	isDev        = true
)

// Setup initializes the logger. If `output` is "stdout", logs to terminal, otherwise to file.
func Setup(output string, level LogLevel, dev bool) error {
	isDev = dev
	currentLevel = level

	var writer io.Writer
	if output == "stdout" {
		writer = os.Stdout
	} else {
		f, err := os.OpenFile(output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		writer = f
	}

	logger = log.New(writer, "", log.LstdFlags|log.Lshortfile)
	return nil
}

func SetRequestID(id string) {
	requestID = id
}

func logf(level LogLevel, tag string, format string, args ...interface{}) {
	if !shouldLog(level) {
		return
	}

	_, file, line, _ := runtime.Caller(2)
	shortFile := file[strings.LastIndex(file, "/")+1:]
	prefix := fmt.Sprintf("%s:%d: [%s]", shortFile, line, level)

	if tag != "" {
		prefix += fmt.Sprintf(" [%s]", tag)
	}
	if requestID != "" {
		prefix += fmt.Sprintf(" [req:%s]", requestID)
	}

	msg := fmt.Sprintf(format, args...)
	logger.Output(3, fmt.Sprintf("%s %s", prefix, msg))
}

func Debug(tag, format string, args ...interface{}) { logf(DEBUG, tag, format, args...) }
func Info(tag, format string, args ...interface{})  { logf(INFO, tag, format, args...) }
func Warn(tag, format string, args ...interface{})  { logf(WARN, tag, format, args...) }

func Error(err error, tag string) {
	if !shouldLog(ERROR) {
		return
	}

	var msg = err.Error()
	if e, ok := err.(*core_errors.Error); ok {
		msg = fmt.Sprintf("%s (code: %s, status: %d)", e.Message, e.Code, e.Status)
	}

	logf(ERROR, tag, msg)

	if isDev {
		if e, ok := err.(*core_errors.Error); ok && e.StackTrace != "" {
			logger.Output(3, "[STACK TRACE] "+e.StackTrace)
		}
	}
}

func Fatal(err error, tag string) {
	Error(err, tag)
	os.Exit(1)
}

func shouldLog(level LogLevel) bool {
	order := map[LogLevel]int{
		DEBUG: 1, INFO: 2, WARN: 3, ERROR: 4, FATAL: 5,
	}
	return order[level] >= order[currentLevel]
}
