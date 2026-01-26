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
		debug:    getLoggingByLevel(logLevel <= debugNumber, "[DEBUG] ", log.LstdFlags),
		info:     getLoggingByLevel(logLevel <= infoNumber, "[INFO] ", log.LstdFlags),
		warning:  getLoggingByLevel(logLevel <= warningNumber, "[WARNING] ", log.LstdFlags),
		error:    getLoggingByLevel(logLevel <= errorNumber, "[ERROR] ", log.LstdFlags|log.Lshortfile),
		critical: getLoggingByLevel(logLevel <= criticalNumber, "[CRITICAL] ", log.LstdFlags|log.Lshortfile),
	}
}

func (l *Logger) Debug(message interface{}) {
	if l.debug != nil && logLevel <= debugNumber {
		l.debug.Printf("%v\n", message)
	}
}

func (l *Logger) Info(message interface{}) {
	if l.info != nil && logLevel <= infoNumber {
		l.info.Printf("%v\n", message)
	}
}

func (l *Logger) Warning(message interface{}) {
	if l.warning != nil && logLevel <= warningNumber {
		l.warning.Printf("%v\n", message)
	}
}

func (l *Logger) Error(message interface{}) {
	if l.error != nil && logLevel <= errorNumber {
		l.error.Printf("%v\n", message)
	}
}

func (l *Logger) Critical(message interface{}) {
	if l.critical != nil && logLevel <= criticalNumber {
		l.critical.Printf("%v\n", message)
	}
}

func (l *Logger) formatMessageWithFields(message interface{}, fields map[string]interface{}) string {
	msg := fmt.Sprintf("%v", message)
	if len(fields) == 0 {
		return msg
	}
	fieldsStr := ""
	for k, v := range fields {
		if fieldsStr != "" {
			fieldsStr += " "
		}
		fieldsStr += fmt.Sprintf("%s=%v", k, v)
	}
	return fmt.Sprintf("%s %s", msg, fieldsStr)
}

func (l *Logger) DebugWithFields(message interface{}, fields map[string]interface{}) {
	if l.debug != nil && logLevel <= debugNumber {
		l.debug.Printf("%s\n", l.formatMessageWithFields(message, fields))
	}
}

func (l *Logger) InfoWithFields(message interface{}, fields map[string]interface{}) {
	if l.info != nil && logLevel <= infoNumber {
		l.info.Printf("%s\n", l.formatMessageWithFields(message, fields))
	}
}

func (l *Logger) WarningWithFields(message interface{}, fields map[string]interface{}) {
	if l.warning != nil && logLevel <= warningNumber {
		l.warning.Printf("%s\n", l.formatMessageWithFields(message, fields))
	}
}

func (l *Logger) ErrorWithFields(message interface{}, fields map[string]interface{}) {
	if l.error != nil && logLevel <= errorNumber {
		l.error.Printf("%s\n", l.formatMessageWithFields(message, fields))
	}
}

func (l *Logger) CriticalWithFields(message interface{}, fields map[string]interface{}) {
	if l.critical != nil && logLevel <= criticalNumber {
		l.critical.Printf("%s\n", l.formatMessageWithFields(message, fields))
	}
}
