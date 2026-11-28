// Package applog crea el logger de una app y escribe el log de cada petición
// con los campos fijos del contrato de la imagen: JSON a stdout con time,
// level, msg, app, version y env en cada línea, de los que cada destino saca
// sus métricas y alertas (spec image-contract, "Logs JSON con campos fijos").
package applog

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// version la fija el build con
// -ldflags "-X github.com/polbarberoart/go-root/platform/applog.version=<commit>".
var version = "dev"

// Version devuelve la versión del binario: el commit en una imagen de la CI,
// "dev" en local.
func Version() string { return version }

// Levels son los valores admitidos de LOG_LEVEL.
var Levels = []string{"debug", "info", "warn", "error"}

// ParseLevel convierte uno de Levels en un slog.Level. Solo en minúsculas,
// como el resto de valores de la configuración (config.OneOf distingue
// mayúsculas).
func ParseLevel(s string) (slog.Level, error) {
	switch s {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	}
	return 0, fmt.Errorf("nivel de log desconocido; valores admitidos: %s", strings.Join(Levels, ", "))
}

// New devuelve un logger JSON sobre w (os.Stdout en una app) con app,
// version y env en cada línea.
func New(w io.Writer, app, env string, level slog.Level) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
	return slog.New(h).With("app", app, "version", version, "env", env)
}
