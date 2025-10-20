package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
)

type VerboseLevel string

const (
	SILENT  VerboseLevel = "SILENT"
	VERBOSE VerboseLevel = "VERBOSE"
	NORMAL  VerboseLevel = "NORMAL"
)

var (
	logger       *log.Logger = nil
	requestID    string
	currentLevel = NORMAL
)

// Setup initializes the logger. If `output` is "stdout", logs to terminal, otherwise to file.
func Setup(level VerboseLevel) error {

	currentLevel = level

	var writer io.Writer
	output := "sdk.log"

	f, err := os.OpenFile(output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	writer = f

	logger = log.New(writer, "", log.LstdFlags|log.Lshortfile)
	return nil
}

func SetRequestID(id string) {
	requestID = id
}

func logf(logLevel string, tag string, format string, args ...interface{}) {
	if !shouldLog(currentLevel) {
		return
	}

	_, file, line, _ := runtime.Caller(2)
	shortFile := file[strings.LastIndex(file, "/")+1:]
	prefix := fmt.Sprintf("%s:%d: [%s]", shortFile, line, logLevel)

	if tag != "" {
		prefix += fmt.Sprintf(" [%s]", tag)
	}
	if requestID != "" {
		prefix += fmt.Sprintf(" [req:%s]", requestID)
	}

	msg := fmt.Sprintf(format, args...)
	logger.Output(3, fmt.Sprintf("%s %s", prefix, msg))
}

func Debug(tag, format string, args ...interface{}) { logf("DEBUG", tag, format, args...) }
func Info(tag, format string, args ...interface{})  { logf("INFO", tag, format, args...) }
func Warn(tag, format string, args ...interface{})  { logf("WARN", tag, format, args...) }

func Error(err error, tag string) {
	if !shouldLog(currentLevel) {
		return
	}

	var msg = err.Error()
	if e, ok := err.(*core_errors.Error); ok {
		if e.Inner != nil {
			msg = fmt.Sprintf(fmt.Sprintf("%s (code: %s, status: %d, inner error: %s)", e.Message, e.Code, e.Status, e.Inner.Error()))
		} else {
			msg = fmt.Sprintf("%s (code: %s, status: %d)", e.Message, e.Code, e.Status)
		}
	}

	logf("ERROR", tag, msg)

	if currentLevel == VERBOSE {
		if e, ok := err.(*core_errors.Error); ok && e.StackTrace != "" {
			logger.Output(3, "[STACK TRACE] "+e.StackTrace)
		}
	}
}

func Fatal(err error, tag string) {
	Error(err, tag)
	os.Exit(1)
}

func shouldLog(level VerboseLevel) bool {
	if logger == nil {
		return false
	}
	if level == NORMAL || level == VERBOSE {
		return true
	} else {
		return false
	}
}
