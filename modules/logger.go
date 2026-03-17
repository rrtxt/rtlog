package logger

import (
	"time"
)

type LogLevel string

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
}

func NewLogger(service string, sinks ...LogSink) *Logger {
	return &Logger{
		service: service,
		sinks:   sinks,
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

	for _, sink := range l.sinks {
		_ = sink.Write(entry)
	}
}

func (l *Logger) Info(msg string) {
	l.log("INFO", msg, nil)
}

func (l *Logger) Error(msg string) {
	l.log("ERROR", msg, nil)
}

type StepLogger struct {
	logger    *Logger
	traceID   string
	stepGroup string
	startTime time.Time
	lastStep  time.Time
}

func (l *Logger) NewStep(stepGroup string) *StepLogger {
	now := time.Now()

	return &StepLogger{
		logger:    l,
		stepGroup: stepGroup,
		startTime: now,
		lastStep:  now,
	}
}

func (s *StepLogger) WithTrace(traceID string) *StepLogger {
	s.traceID = traceID
	return s
}

func (s *StepLogger) Log(step string, fields map[string]interface{}) {
	now := time.Now()

	duration := now.Sub(s.lastStep).Milliseconds()

	entry := LogEntry{
		Timestamp:  now,
		Level:      "INFO",
		Service:    s.logger.service,
		StepGroup:  s.stepGroup,
		Step:       step,
		TraceID:    s.traceID,
		DurationMs: duration,
		Fields:     fields,
	}

	s.lastStep = now

	for _, sink := range s.logger.sinks {
		_ = sink.Write(entry)
	}
}

func (s *StepLogger) Done() {
	now := time.Now()

	total := now.Sub(s.startTime).Milliseconds()

	entry := LogEntry{
		Timestamp:  now,
		Level:      "INFO",
		Service:    s.logger.service,
		StepGroup:  s.stepGroup,
		TraceID:    s.traceID,
		Message:    "step completed",
		DurationMs: total,
	}

	for _, sink := range s.logger.sinks {
		_ = sink.Write(entry)
	}
}

func (s *StepLogger) Fail(err error) {
	now := time.Now()

	total := now.Sub(s.startTime).Milliseconds()

	entry := LogEntry{
		Timestamp:  now,
		Level:      "ERROR",
		Service:    s.logger.service,
		StepGroup:  s.stepGroup,
		TraceID:    s.traceID,
		Message:    "step failed",
		Error:      err.Error(),
		DurationMs: total,
	}

	for _, sink := range s.logger.sinks {
		_ = sink.Write(entry)
	}
}
