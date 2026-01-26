package console

import (
	"fmt"
	"log"
	"os"
)

var Log *Logger

var logLevel int

const (
	debugNumber = 10 * (iota + 1)
	infoNumber
	warningNumber
	errorNumber
	criticalNumber
)

type Logger struct {
	debug    *log.Logger
	info     *log.Logger
	warning  *log.Logger
	error    *log.Logger
	critical *log.Logger
}

func getLoggingByLevel(condition bool, prefix string, flags int) *log.Logger {
	if condition {
		return log.New(os.Stdout, prefix, flags)
	}
	return nil
}

func InitLogger(level int) {
	logLevel = level

	Log = &Logger{
		debug:    getLoggingByLevel(true, "[DEBUG] ", log.LstdFlags),
		info:     getLoggingByLevel(true, "[INFO] ", log.LstdFlags),
		warning:  getLoggingByLevel(true, "[WARNING] ", log.LstdFlags),
		error:    getLoggingByLevel(true, "[ERROR] ", log.LstdFlags|log.Lshortfile),
		critical: getLoggingByLevel(true, "[CRITICAL] ", log.LstdFlags|log.Lshortfile),
	}
}

func formatError(err interface{}) string {
	switch v := err.(type) {
	case error:
		return v.Error()
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (l *Logger) Debug(message interface{}) {
	if logLevel <= debugNumber {
		l.debug.Println(formatError(message))
	}
}

func (l *Logger) Info(message interface{}) {
	if logLevel <= infoNumber {
		l.info.Println(formatError(message))
	}
}

func (l *Logger) Warning(message interface{}) {
	if logLevel <= warningNumber {
		l.warning.Println(formatError(message))
	}
}

func (l *Logger) Error(message interface{}) {
	if logLevel <= errorNumber {
		l.error.Println(formatError(message))
	}
}

func (l *Logger) Critical(message interface{}) {
	if logLevel <= criticalNumber {
		l.critical.Println(formatError(message))
	}
}
