//go:build integration

package db_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/db"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

func migrationSet(n int) fstest.MapFS {
	all := []struct{ name, stmt string }{
		{"00001_a.sql", "CREATE TABLE a (id int PRIMARY KEY);"},
		{"00002_b.sql", "CREATE TABLE b (id int PRIMARY KEY);"},
		{"00003_c.sql", "ALTER TABLE a ADD COLUMN name text;"},
	}
	fsys := fstest.MapFS{}
	for _, m := range all[:n] {
		fsys[m.name] = &fstest.MapFile{Data: []byte("-- +goose Up\n" + m.stmt + "\n")}
	}
	return fsys
}

type fixture struct {
	pool *pgxpool.Pool
	logs *bytes.Buffer
}

// newDB crea una BD de test con las n primeras migraciones aplicadas (0:
// vacía, sin tabla de versiones) y un pool abierto sobre ella.
func newDB(t *testing.T, applied int) fixture {
	t.Helper()
	url := config.NewSecret(pgtest.New(t))
	if applied > 0 {
		if err := migrate.Up(t.Context(), url, migrationSet(applied), slog.New(slog.DiscardHandler), ""); err != nil {
			t.Fatal(err)
		}
	}
	pool, err := db.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return fixture{pool: pool, logs: &bytes.Buffer{}}
}

func (f fixture) check(t *testing.T, binary int) error {
	t.Helper()
	return db.CheckSchema(t.Context(), f.pool, migrationSet(binary), slog.New(slog.NewJSONHandler(f.logs, nil)))
}

// Spec "El arranque no escribe en la BD", escenario "BD vacía".
func TestCheckSchemaEmptyDatabaseIsNotTouched(t *testing.T) {
	// Escenario: image-contract › El arranque no escribe en la BD › BD vacía
	f := newDB(t, 0)
	err := f.check(t, 2)
	// Errorf, no Fatalf: la comprobación de "no escribe" de abajo tiene que
	// ejecutarse aunque el error sea otro.
	if !errors.Is(err, db.ErrNotMigrated) {
		t.Errorf("BD vacía: error = %v, quiero db.ErrNotMigrated", err)
	}
	if err != nil && !strings.Contains(err.Error(), "migrate") {
		t.Errorf("el error tiene que pedir migrate: %v", err)
	}
	var tables int
	if err := f.pool.QueryRow(t.Context(),
		"SELECT count(*) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog', 'information_schema')").Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables != 0 {
		t.Errorf("[El arranque no escribe en la BD] tras CheckSchema la BD tiene %d tablas, quiero 0", tables)
	}
}

// Spec "Comprobación del esquema al arrancar".
func TestCheckSchemaVersions(t *testing.T) {
	// Escenario: image-contract › Comprobación del esquema al arrancar › BD por detrás
	// Escenario: image-contract › Comprobación del esquema al arrancar › BD al día
	// Escenario: image-contract › Comprobación del esquema al arrancar › BD por delante (vuelta atrás)
	cases := []struct {
		name            string
		applied, binary int
		wantErr         error
		wantWarn        bool
	}{
		{"BD por detrás", 2, 3, db.ErrBehind, false},
		{"BD al día", 3, 3, nil, false},
		{"BD por delante (vuelta atrás)", 3, 2, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newDB(t, c.applied)
			err := f.check(t, c.binary)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("error = %v, quiero %v", err, c.wantErr)
			}
			logs := f.logs.String()
			warned := strings.Contains(logs, `"level":"WARN"`)
			if warned != c.wantWarn {
				t.Errorf("aviso en el log = %v, quiero %v:\n%s", warned, c.wantWarn, logs)
			}
			if c.wantWarn && (!strings.Contains(logs, `"db_version":3`) || !strings.Contains(logs, `"binary_version":2`)) {
				t.Errorf("el aviso tiene que llevar las dos versiones:\n%s", logs)
			}
		})
	}
}

func TestCheckSchemaDatabaseDown(t *testing.T) {
	pool, err := db.Open(t.Context(), config.NewSecret("postgres://nadie@127.0.0.1:1/nada?connect_timeout=1"))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := db.CheckSchema(t.Context(), pool, migrationSet(1), slog.New(slog.DiscardHandler)); err == nil {
		t.Error("con la BD caída, CheckSchema = nil, quiero error")
	}
}
