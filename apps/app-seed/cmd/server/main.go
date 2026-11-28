// app-seed es la app plantilla de go-root: una página que saluda al usuario
// de Postgres y trae un fragmento con htmx (spec app-home). Cumple el
// contrato de la imagen (spec image-contract) con los paquetes de
// platform/.
//
// Uso: app-seed serve | app-seed migrate
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/polbarberoart/go-root/apps/app-seed/db/migrations"
	"github.com/polbarberoart/go-root/apps/app-seed/internal/home"
	"github.com/polbarberoart/go-root/apps/app-seed/internal/queries"
	"github.com/polbarberoart/go-root/apps/app-seed/static"
	"github.com/polbarberoart/go-root/platform/applog"
	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/db"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/server"
)

const appName = "app-seed"

const usage = "uso: " + appName + " <subcomando>\nsubcomandos: serve, migrate\n"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// run devuelve el código de salida.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	cmd := args[0]
	if cmd != "serve" && cmd != "migrate" {
		_, _ = fmt.Fprintf(stderr, "subcomando desconocido\n%s", usage)
		return 2
	}

	cfg, err := loadConfig(config.FromEnviron())
	if err != nil {
		// Antes de tener logger: el único texto sin estructura permitido.
		_, _ = fmt.Fprintf(stderr, "%s: configuración no válida:\n%v\n", appName, err)
		return 1
	}
	logger := applog.New(stdout, appName, cfg.env, cfg.logLevel)

	switch cmd {
	case "serve":
		err = serve(ctx, logger, cfg)
		if err != nil {
			logger.ErrorContext(ctx, "exit", "error", err.Error())
		}
	case "migrate":
		// migrate.Up ya escribe la línea de fin de proceso con el error, y
		// tiene que ser la última (spec image-contract, "Fin de un proceso").
		err = migrate.Up(ctx, cfg.databaseURL, migrations.FS, logger, cfg.appRole)
	}
	if err != nil {
		return 1
	}
	return 0
}

type appConfig struct {
	port            int
	env             string
	databaseURL     config.Secret
	appRole         string // solo migrate: rol de serve al que concede permisos
	logLevel        slog.Level
	shutdownDelay   time.Duration
	shutdownTimeout time.Duration
}

func loadConfig(e *config.Env) (appConfig, error) {
	c := appConfig{
		port:            e.Int("PORT", 8080, 1, 65535),
		env:             e.RequiredOneOf("APP_ENV", "local", "dev", "pro"),
		databaseURL:     e.Secret("DATABASE_URL"),
		appRole:         e.Optional("DATABASE_APP_ROLE", ""),
		shutdownDelay:   e.Duration("SHUTDOWN_DELAY", 2*time.Second),
		shutdownTimeout: e.Duration("SHUTDOWN_TIMEOUT", 7*time.Second),
	}
	level := e.OneOf("LOG_LEVEL", "info", applog.Levels...)
	// La sintaxis de DATABASE_URL se valida aquí para nombrarla junto al
	// resto de variables mal (auditoría externa del 28-11-2026, hallazgo
	// 15). db.ParseConfig nunca devuelve el valor ni el error de pgx.
	var urlErr error
	if c.databaseURL.Reveal() != "" {
		_, urlErr = db.ParseConfig(c.databaseURL)
	}
	if err := errors.Join(e.Err(), urlErr); err != nil {
		return appConfig{}, err
	}
	var err error
	c.logLevel, err = applog.ParseLevel(level)
	return c, err
}

// serve abre el pool, comprueba el esquema antes de abrir el puerto (nunca
// migra ni escribe) y sirve con el ping a la BD como /readyz, desde su
// propio pool de una conexión (db.OpenProbe).
func serve(ctx context.Context, logger *slog.Logger, cfg appConfig) error {
	pool, err := db.Open(ctx, cfg.databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.CheckSchema(ctx, pool, migrations.FS, logger); err != nil {
		return err
	}
	probe, err := db.OpenProbe(ctx, cfg.databaseURL)
	if err != nil {
		return err
	}
	defer probe.Close()

	return server.Run(ctx, logger, server.Options{
		Port:            cfg.port,
		ShutdownDelay:   cfg.shutdownDelay,
		ShutdownTimeout: cfg.shutdownTimeout,
		Timeouts:        server.DefaultTimeouts,
		Ready:           probe.Ping,
	}, newApp(queries.New(pool), logger))
}

// newApp monta las rutas de la app con sus cabeceras básicas.
func newApp(q *queries.Queries, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	home.New(q, logger).Register(mux)
	static.Register(mux)
	return withBaseHeaders(mux)
}

// withBaseHeaders pone en toda respuesta de la app las cabeceras de
// seguridad que no dependen de la ruta: el navegador no adivina el tipo de
// un fichero (nosniff) y no envía la URL de la página a otros sitios
// (no-referrer; docs/base/seguridad.md). /healthz y /readyz son de
// platform/ y no pasan por aquí. Sube a platform/ con el endurecimiento HTTP,
// aplazado al primer proyecto (docs/base/decisiones.md, "Alcance de la
// base"; auditoría externa del 28-11-2026, hallazgo 12).
func withBaseHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
