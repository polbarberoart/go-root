//go:build integration

package migrations_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/polbarberoart/go-root/apps/app-seed/db/migrations"
	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

// Las migraciones embebidas de la app se aplican sobre una BD vacía y
// dejan el usuario sintético que saluda la página de inicio.
// Escenario: app-home › Usuario sintético en la migración › BD recién migrada
func TestMigrationsCreateSyntheticUser(t *testing.T) {
	url := pgtest.New(t)
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	if err := migrate.Up(t.Context(), config.NewSecret(url), migrations.FS, logger, ""); err != nil {
		t.Fatalf("migrate.Up: %v", err)
	}

	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()

	rows, err := conn.Query(t.Context(), "SELECT name FROM users ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "Ada Seed" {
		t.Fatalf("usuarios = %q; se esperaba solo %q", names, "Ada Seed")
	}
}

// checkViolation es el SQLSTATE de check_violation (PostgreSQL 18,
// Appendix A, "PostgreSQL Error Codes").
const checkViolation = "23514"

// El CHECK de users limita el nombre a entre 1 y 100 caracteres en la
// propia BD.
// Escenario: app-home › Usuario sintético en la migración › Nombre fuera de rango
func TestUsersNameLength(t *testing.T) {
	url := pgtest.New(t)
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	if err := migrate.Up(t.Context(), config.NewSecret(url), migrations.FS, logger, ""); err != nil {
		t.Fatalf("migrate.Up: %v", err)
	}
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()

	tests := []struct {
		name   string
		value  string
		reject bool
	}{
		{"vacío", "", true},
		{"un carácter", "A", false},
		{"100 caracteres", strings.Repeat("ñ", 100), false},
		{"101 caracteres", strings.Repeat("ñ", 101), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := conn.Exec(t.Context(), "INSERT INTO users (name) VALUES ($1)", tt.value)
			if !tt.reject {
				if err != nil {
					t.Fatalf("se rechazó un nombre válido: %v", err)
				}
				return
			}
			pgErr, ok := errors.AsType[*pgconn.PgError](err)
			if !ok || pgErr.Code != checkViolation {
				t.Fatalf("error = %v; se esperaba una violación del CHECK (%s)", err, checkViolation)
			}
		})
	}
}
