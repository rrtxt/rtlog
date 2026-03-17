package logger

import "time"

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
