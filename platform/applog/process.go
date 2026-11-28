package applog

import (
	"context"
	"log/slog"
	"time"
)

// ProcessFinished escribe la última línea de un proceso que termina (migrate
// y, en el futuro, los procesos programados): process, outcome (ok o error)
// y duration_ms. Con ella, la monitorización detecta los fallos y, por su
// ausencia, los procesos que no corren (spec image-contract, "Fin de un proceso").
func ProcessFinished(ctx context.Context, logger *slog.Logger, process string, start time.Time, err error) {
	attrs := []slog.Attr{
		slog.String("process", process),
		slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
	}
	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
		attrs = append(attrs, slog.String("outcome", "error"), slog.String("error", err.Error()))
	} else {
		attrs = append(attrs, slog.String("outcome", "ok"))
	}
	logger.LogAttrs(ctx, level, "process finished", attrs...)
}
