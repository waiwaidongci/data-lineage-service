package logging

import (
	"log/slog"
	"os"
	"strings"
)

var levelNames = []string{"DEBUG", "INFO", "WARN", "ERROR"}

func LevelNames() []string {
	out := make([]string, len(levelNames))
	copy(out, levelNames)
	return out
}

func New(level string) *slog.Logger {
	var l slog.Level
	switch strings.ToUpper(level) {
	case "DEBUG":
		l = slog.LevelDebug
	case "WARN":
		l = slog.LevelWarn
	case "ERROR":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}

func LevelLabels() []string {
	out := make([]string, 3)
	copy(out, levelNames[:3])
	return out
}
