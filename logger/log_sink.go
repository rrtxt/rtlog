package logger

import (
	"encoding/json"
	"os"
)

// Later add log sink to log file, elasticsearch, or terminal
type LogSink interface {
	Write(entry LogEntry) error
	WriteBatch(entries []LogEntry) error
}

type FileSink struct {
	file *os.File
}

func NewFileSink(path string) (*FileSink, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}

	return &FileSink{file: f}, nil
}

func (f *FileSink) Write(entry LogEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	_, err = f.file.Write(append(data, '\n'))
	return err
}

func (f *FileSink) WriteBatch(entries []LogEntry) error {
	for _, entry := range entries {
		err := f.Write(entry)
		if err != nil {
			return err
		}
	}

	return nil
}
