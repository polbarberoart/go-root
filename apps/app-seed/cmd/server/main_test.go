package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/apps/app-seed/internal/queries"
	"github.com/polbarberoart/go-root/apps/app-seed/static"
	"github.com/polbarberoart/go-root/platform/config"
)

// Escenario: image-contract › Subcomandos explícitos › Subcomando desconocido
func TestRunUnknownSubcommand(t *testing.T) {
	for _, args := range [][]string{nil, {"servir"}, {"serve", "extra"}} {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), args, &stdout, &stderr)
		if code == 0 {
			t.Errorf("run(%q) = 0; se esperaba un código distinto de cero", args)
		}
		if !strings.Contains(stderr.String(), "serve") || !strings.Contains(stderr.String(), "migrate") {
			t.Errorf("run(%q): la salida no nombra serve y migrate: %q", args, stderr.String())
		}
	}
}

// Escenario: image-contract › Configuración por variables de entorno › Falta una variable obligatoria
func TestRunMissingDatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"serve"}, &stdout, &stderr); code == 0 {
		t.Fatal("serve sin DATABASE_URL terminó con 0")
	}
	if !strings.Contains(stderr.String(), "DATABASE_URL") {
		t.Errorf("el error no nombra DATABASE_URL: %q", stderr.String())
	}
}

// migrate recibe el rol de serve de DATABASE_APP_ROLE: si la app dejara de
// leerlo, el job de migración terminaría bien sin conceder nada y serve
// fallaría solo al desplegar (hallazgo de una revisión de código).
// Escenario: image-contract › Permisos del rol de la app tras migrate › Rol configurado
func TestLoadConfigReadsAppRole(t *testing.T) {
	t.Setenv("APP_ENV", "dev")
	t.Setenv("DATABASE_URL", "postgres://u:p@127.0.0.1:5432/app")
	t.Setenv("DATABASE_APP_ROLE", "app_seed_app")
	cfg, err := loadConfig(config.FromEnviron())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.appRole != "app_seed_app" {
		t.Errorf("appRole = %q; se esperaba app_seed_app", cfg.appRole)
	}
}

// Al fallar migrate, su última línea de log es la de fin de proceso, sin
// una línea "exit" detrás que repita el error (auditoría externa del
// 28-11-2026, hallazgo 4). La URL es válida pero no hay nadie escuchando.
// Escenario: image-contract › Fin de un proceso › Migrate termina
func TestRunMigrateErrorLastLine(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DATABASE_URL", "postgres://u:p@127.0.0.1:1/x?connect_timeout=1")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"migrate"}, &stdout, &stderr); code == 0 {
		t.Fatal("migrate contra una BD que no responde terminó con 0")
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	last := lines[len(lines)-1]
	if !strings.Contains(last, `"msg":"process finished"`) || !strings.Contains(last, `"outcome":"error"`) {
		t.Errorf("la última línea no es la de fin de proceso con error: %s\nlog completo:\n%s", last, stdout.String())
	}
}

// Una DATABASE_URL que no se puede leer se nombra junto al resto de
// variables mal, antes de abrir el logger, y sin su valor (auditoría
// externa del 28-11-2026, hallazgo 15).
// Escenario: image-contract › Configuración por variables de entorno › Varias variables mal
// Escenario: image-contract › Errores sin valores de configuración › Valor no válido con un secreto
func TestLoadConfigInvalidDatabaseURL(t *testing.T) {
	const secret = "s3cr3t-pw"
	t.Setenv("APP_ENV", "local")
	t.Setenv("PORT", "abc")
	t.Setenv("DATABASE_URL", "postgres//u:"+secret+"@db/app")
	_, err := loadConfig(config.FromEnviron())
	if err == nil {
		t.Fatal("loadConfig aceptó una DATABASE_URL que no se puede leer")
	}
	for _, name := range []string{"PORT", "DATABASE_URL"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("el error no nombra %s: %v", name, err)
		}
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("el error lleva el valor: %v", err)
	}
}

// Toda respuesta de la app lleva las cabeceras básicas, también un 404 o
// el fichero de htmx (auditoría externa del 28-11-2026, hallazgo 12).
// Escenario: app-home › Cabeceras básicas › Cualquier respuesta de la app
// Va contra newApp, lo que sirve serve: si las rutas dejaran de pasar por
// withBaseHeaders, falla. Sin BD: ninguna de estas rutas la consulta.
func TestBaseHeaders(t *testing.T) {
	h := newApp(queries.New(nil), slog.New(slog.DiscardHandler))
	for _, path := range []string{"/static/" + static.HTMX, "/no-existe"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q, quiero nosniff", path, got)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
			t.Errorf("%s: Referrer-Policy = %q, quiero no-referrer", path, got)
		}
	}
}
