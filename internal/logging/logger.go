package logging

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
)

type Logger interface {
	WithFields(fields map[string]any) Logger
	Info(msg string)
	Error(msg string, err error)
}

type stdLogger struct {
	fields map[string]any
}

func New() Logger {
	return &stdLogger{fields: make(map[string]any)}
}

func (l *stdLogger) WithFields(fields map[string]any) Logger {
	merged := make(map[string]any, len(l.fields)+len(fields))
	for k, v := range l.fields {
		merged[k] = v
	}
	for k, v := range fields {
		merged[k] = v
	}
	return &stdLogger{fields: merged}
}

func (l *stdLogger) Info(msg string) {
	log.Printf("INFO %s | %v", msg, l.fields)
}

func (l *stdLogger) Error(msg string, err error) {
	log.Printf("ERROR %s | %v | err=%v", msg, l.fields, err)
}

func UserHash(uid string) string {
	sum := sha256.Sum256([]byte(uid))
	return hex.EncodeToString(sum[:])[:8]
}
