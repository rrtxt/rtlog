package logger

import (
	"time"
)

type LogEntry struct {
	Timestamp  time.Time              `json:"timestamp"`
	Level      string                 `json:"level"`
	Service    string                 `json:"service"`
	Message    string                 `json:"message"`
	TraceID    string                 `json:"trace_id,omitempty"`
	StepGroup  string                 `json:"step_group,omitempty"`
	Step       string                 `json:"step,omitempty"`
	DurationMs int64                  `json:"duration_ms,omitempty"`
	Fields     map[string]interface{} `json:"fields,omitempty"`
	Error      string                 `json:"error,omitempty"`
}

// Later add log sink to log file, elasticsearch, or terminal
type LogSink interface {
	Write(entry LogEntry) error
}

type Logger struct {
	service string
	sinks   []LogSink

	ch   chan LogEntry
	quit chan struct{}
}

func NewLogger(service string, bufferSize int, sinks ...LogSink) *Logger {
	l := &Logger{
		service: service,
		sinks:   sinks,
		ch:      make(chan LogEntry, bufferSize),
		quit:    make(chan struct{}),
	}

	go l.startWorker()

	return l
}

func (l *Logger) startWorker() {
	for {
		select {
		case entry, ok := <-l.ch:
			if !ok {
				return
			}

			for _, sink := range l.sinks {
				_ = sink.Write(entry)
			}

		case <-l.quit:
			return
		}
	}
}

func (l *Logger) dispatch(entry LogEntry) {
	select {
	case l.ch <- entry:
		// success
	default:
		// Sync write when channel full
		for _, sink := range l.sinks {
			_ = sink.Write(entry)
		}
	}
}

func (l *Logger) Close() {
	close(l.quit)
	close(l.ch)

	for entry := range l.ch {
		for _, sink := range l.sinks {
			_ = sink.Write(entry)
		}
	}
}

func (l *Logger) log(level string, message string, fields map[string]interface{}) {
	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Service:   l.service,
		Message:   message,
		Fields:    fields,
	}

	l.dispatch(entry)
}

func (l *Logger) Info(msg string) {
	l.log("INFO", msg, nil)
}

func (l *Logger) Error(msg string) {
	l.log("ERROR", msg, nil)
}
