package logger

import (
	"io"
	"log"
	"os"
	"reflect"
)

type Logger struct {
	logger *log.Logger
}

func NewLogger(w *io.Writer) *Logger {
	var writer io.Writer = os.Stdout
	if w != nil {
		writer = *w
	}

	return &Logger{
		logger: log.New(writer, "", log.LstdFlags),
	}
}

func (l *Logger) InfoWithObject(msg string, obj any) {
	sanitized := redactPHI(obj)
	l.logger.Printf("%s: %+v", msg, sanitized)
}

func redactPHI(obj any) any {
	val := reflect.ValueOf(obj)

	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return obj
	}

	sanitized := reflect.New(val.Type()).Elem()

	for i := 0; i < val.NumField(); i++ {
		field := val.Type().Field(i)
		value := val.Field(i)

		if field.Tag.Get("phi") == "true" {
			if value.Kind() == reflect.String {
				sanitized.Field(i).Set(reflect.ValueOf("[REDACTED]"))
			}

			// This continue will skip setting the value of non-string PHI data, effectively zeroing it out
			// if the objects this function handles became more complicated or nested we might want to recurse here instead
			continue
		}

		sanitized.Field(i).Set(value)
	}

	return sanitized.Interface()
}
