package profiler

import (
	"log/slog"
	"os"
)

// EventType represents the event type
type EventType int

// Event types
const (
	InfoEvent = iota
	ErrorEvent
)

// EventHandler function to handle log events
type EventHandler func(t EventType, v string, args ...any)

// DefaultEventHandler returns an EventHandler that writes structured text logs to stderr.
func DefaultEventHandler() EventHandler {
	l := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	return func(eventType EventType, msg string, args ...any) {
		switch eventType {
		case InfoEvent:
			//nolint:sloglint // msg is caller-provided, the API is fixed by EventHandler
			l.Info(msg, args...)
		case ErrorEvent:
			//nolint:sloglint // msg is caller-provided, the API is fixed by EventHandler
			l.Error(msg, args...)
		}
	}
}
