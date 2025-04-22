// package logger

// import (
// 	"fmt"
// 	"io"
// 	"log"
// 	"os"
// 	"runtime"
// 	"time"
// )

// type LogLevel string

// const (
// 	DEBUG LogLevel = "DEBUG"
// 	INFO  LogLevel = "INFO"
// 	WARN  LogLevel = "WARN"
// 	ERROR LogLevel = "ERROR"
// 	FATAL LogLevel = "FATAL"
// )

// type Config struct {
// 	Output           string
// 	MinLevel         LogLevel
// 	EnableStackTrace bool
// 	ShowCaller       bool
// }

// var (
// 	logWriter io.Writer
// 	cfg       Config
// 	prefix    string
// )

// func InitLogger(c Config) error {
// 	cfg = c
// 	if cfg.Output == "stdout" {
// 		logWriter = os.Stdout
// 	} else {
// 		f, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
// 		if err != nil {
// 			return err
// 		}
// 		logWriter = f
// 	}

// 	log.SetOutput(logWriter)
// 	log.SetFlags(log.LstdFlags) // 2025/04/17 10:13:51
// 	return nil
// }

// func SetRequestID(id string) {
// 	prefix = fmt.Sprintf("[request:%s] ", id)
// }

// func logWithLevel(level LogLevel, format string, args ...interface{}) {
// 	if !shouldLog(level) {
// 		return
// 	}

// 	fileLine := ""
// 	if cfg.ShowCaller {
// 		_, file, line, ok := runtime.Caller(2)
// 		if ok {
// 			short := file
// 			if idx := len(file) - len("/"+file); idx > 0 {
// 				short = file[idx+1:]
// 			}
// 			fileLine = fmt.Sprintf("%s:%d: ", short, line)
// 		}
// 	}

// 	msg := fmt.Sprintf(format, args...)
// 	log.Printf("%s%s[%s] %s%s", fileLine, "", level, prefix, msg)

// 	if level == ERROR || level == FATAL {
// 		if cfg.EnableStackTrace {
// 			log.Printf("[STACK TRACE] %s", debugStack())
// 		}
// 	}
// 	if level == FATAL {
// 		os.Exit(1)
// 	}
// }

// func debugStack() string {
// 	buf := make([]byte, 2048)
// 	n := runtime.Stack(buf, false)
// 	return string(buf[:n])
// }

// func shouldLog(level LogLevel) bool {
// 	order := map[LogLevel]int{
// 		DEBUG: 1, INFO: 2, WARN: 3, ERROR: 4, FATAL: 5,
// 	}
// 	return order[level] >= order[cfg.MinLevel]
// }

// // Level shortcuts

// func Debug(format string, args ...interface{}) { logWithLevel(DEBUG, format, args...) }
// func Info(format string, args ...interface{})  { logWithLevel(INFO, format, args...) }
// func Warn(format string, args ...interface{})  { logWithLevel(WARN, format, args...) }
// func Error(format string, args ...interface{}) { logWithLevel(ERROR, format, args...) }
// func Fatal(format string, args ...interface{}) { logWithLevel(FATAL, format, args...) }

// func LogDuration(start time.Time, name string) {
// 	duration := time.Since(start)
// 	logWithLevel(INFO, "%s took %s", name, duration)
// }

package logger

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
	"strings"

	core_errors "gitlab.com/l3178/sdk-go/core/errors"
)

var base *log.Logger

// Setup initializes the logger with the given output (e.g., os.Stdout or a file)
func Setup(output string) error {

	var logWriter io.Writer

	if output == "stdout" {
		logWriter = os.Stdout
	} else {
		f, err := os.OpenFile(output, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		logWriter = f
	}
	base = log.New(logWriter, "", log.LstdFlags|log.Lshortfile)
	// log.SetOutput(logWriter)
	base.SetFlags(log.LstdFlags) // 2025/04/17 10:13:51
	return nil
}

func ensure() {
	if base == nil {
		Setup("stdout")
	}
}

func prefix(level string, tag, reqID string) string {
	parts := []string{"[" + level + "]"}
	if tag != "" {
		parts = append(parts, "["+tag+"]")
	}
	if reqID != "" {
		parts = append(parts, "[req:"+reqID+"]")
	}
	return strings.Join(parts, " ")
}

func Debug(format string, v ...interface{}) {
	ensure()
	base.Output(2, fmt.Sprintf("%s "+format, append([]interface{}{prefix("DEBUG", "", "")}, v...)...))
}

func Info(format string, v ...interface{}) {
	ensure()
	base.Output(2, fmt.Sprintf("%s "+format, append([]interface{}{prefix("INFO", "", "")}, v...)...))
}

func Warn(format string, v ...interface{}) {
	ensure()
	base.Output(2, fmt.Sprintf("%s "+format, append([]interface{}{prefix("WARN", "", "")}, v...)...))
}

func Error(format error, v ...interface{}) {
	ensure()
	msg := fmt.Sprintf("%s "+format.Error(), append([]interface{}{prefix("ERROR", "", "")}, v...)...)
	base.Output(2, msg)
	if e, ok := format.(*core_errors.Error); ok {
		base.Output(2, e.StackTrace)
	}

	var e *core_errors.Error
	if errors.As(format, &e) {
		base.Output(2, e.StackTrace)

	}
}

func Fatal(format string, v ...interface{}) {
	ensure()
	msg := fmt.Sprintf("%s "+format, append([]interface{}{prefix("FATAL", "", "")}, v...)...)
	base.Output(2, msg)
	base.Output(2, string(debug.Stack()))
	panic(msg)
}
