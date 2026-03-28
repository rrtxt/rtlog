package logger

import (
	"sync"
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

type Logger struct {
	service string
	sinks   []LogSink

	batchSize int
	ch        chan LogEntry

	wg        sync.WaitGroup
	closeOnce sync.Once
}

func NewLogger(service string, bufferSize, batchSize int, sinks ...LogSink) *Logger {
	l := &Logger{
		service:   service,
		sinks:     sinks,
		ch:        make(chan LogEntry, bufferSize),
		batchSize: batchSize,
	}

	l.wg.Add(1)
	go l.startWorker()

	return l
}

func (l *Logger) startWorker() {
	defer l.wg.Done()

	batch := make([]LogEntry, 0, l.batchSize)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case entry, ok := <-l.ch:
			if !ok {
				if len(batch) > 0 {
					l.flushBatch(batch)
				}
				return
			}

			batch = append(batch, entry)

			if len(batch) >= l.batchSize {
				l.flushBatch(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				l.flushBatch(batch)
				batch = batch[:0]
			}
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

func (l *Logger) flushBatch(batch []LogEntry) {
	for _, sink := range l.sinks {
		sink.WriteBatch(batch)
	}
}

func (l *Logger) Close() {
	l.closeOnce.Do(func() {
		close(l.ch)
		l.wg.Wait()
	})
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
