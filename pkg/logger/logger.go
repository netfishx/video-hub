// Package logger initializes the global structured logger using slog.
package logger

import (
	"io"
	"log/slog"
	"os"
)

// Init configures the global slog.Default() with a JSON handler.
// Output goes to w (pass os.Stdout for production).
func Init(w io.Writer, service, version string) {
	if w == nil {
		w = os.Stdout
	}
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(h).With(
		slog.String("service", service),
		slog.String("version", version),
	)
	slog.SetDefault(logger)
}
