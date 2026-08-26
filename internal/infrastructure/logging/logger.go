package logging

import (
	"log/slog"
	"os"
	"strings"
)

var levelNames = []string{"DEBUG", "INFO", "WARN", "ERROR"}

func LevelNames() []string { return levelNames }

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

func LevelLabels() []string { return levelNames[:3] }
