package logger

import (
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
)

var Logger *slog.Logger

func Init() {
	Logger = slog.New(
		tint.NewTextHandler(os.Stdout, &tint.Options{
			Level: slog.LevelDebug,
		}),
	)

	slog.SetDefault(Logger)
}
