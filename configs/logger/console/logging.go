package console

import (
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

func (l *Logger) Debug(message string) {
	if logLevel <= debugNumber {
		l.debug.Println(message)
	}
}

func (l *Logger) Info(message string) {
	if logLevel <= infoNumber {
		l.info.Println(message)
	}
}

func (l *Logger) Warning(message string) {
	if logLevel <= warningNumber {
		l.warning.Println(message)
	}
}

func (l *Logger) Error(message string) {
	if logLevel <= errorNumber {
		l.error.Println(message)
	}
}

func (l *Logger) Critical(message string) {
	if logLevel <= criticalNumber {
		l.error.Println(message)
	}
}
