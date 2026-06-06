package logger

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type Logger struct {
	level string
	log   *log.Logger
	file  *os.File
}

func New(level, filePath string, includeStdout bool) (*Logger, error) {
	level = strings.ToLower(strings.TrimSpace(level))
	if level == "" {
		level = "info"
	}

	writers := []io.Writer{}
	if includeStdout {
		writers = append(writers, os.Stdout)
	}

	var file *os.File
	if strings.TrimSpace(filePath) != "" {
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, err
		}
		f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		file = f
		writers = append(writers, f)
	}

	if len(writers) == 0 {
		writers = append(writers, io.Discard)
	}

	return &Logger{
		level: level,
		log:   log.New(io.MultiWriter(writers...), "", log.LstdFlags),
		file:  file,
	}, nil
}

func (l *Logger) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	return l.file.Close()
}

func (l *Logger) Infof(format string, args ...any) {
	l.log.Printf("[INFO] "+format, args...)
}

func (l *Logger) Debugf(format string, args ...any) {
	if l.level == "debug" {
		l.log.Printf("[DEBUG] "+format, args...)
	}
}

func (l *Logger) Errorf(format string, args ...any) {
	l.log.Printf("[ERROR] "+format, args...)
}
