package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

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

// Escenario: image-contract › Configuración por variables de entorno › (sin DATABASE_URL)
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
// fallaría solo al desplegar (hallazgo de /code-review en fde-platform).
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
