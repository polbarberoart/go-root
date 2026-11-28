//go:build integration

package migrate_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

func sqlFile(stmt string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("-- +goose Up\n" + stmt + "\n")}
}

func migrations() fstest.MapFS {
	return fstest.MapFS{
		"00001_a.sql": sqlFile("CREATE TABLE a (id int PRIMARY KEY);"),
		"00002_b.sql": sqlFile("CREATE TABLE b (id int PRIMARY KEY);"),
		"00003_c.sql": sqlFile("ALTER TABLE a ADD COLUMN name text;"),
	}
}

// applied devuelve cuántas veces figura aplicada cada versión.
func applied(t *testing.T, url string) map[int64]int {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()
	rows, err := conn.Query(t.Context(),
		"SELECT version_id, count(*) FROM goose_db_version WHERE version_id > 0 AND is_applied GROUP BY version_id")
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]int{}
	for rows.Next() {
		var v int64
		var n int
		if err := rows.Scan(&v, &n); err != nil {
			t.Fatal(err)
		}
		out[v] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func wantApplied(t *testing.T, got map[int64]int, versions ...int64) {
	t.Helper()
	if len(got) != len(versions) {
		t.Errorf("versiones aplicadas = %v, quiero %v una vez cada una", got, versions)
	}
	for _, v := range versions {
		if got[v] != 1 {
			t.Errorf("versión %d aplicada %d veces, quiero 1 (aplicadas: %v)", v, got[v], got)
		}
	}
}

func up(t *testing.T, url string, fsys fstest.MapFS, logs *bytes.Buffer) error {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	return migrate.Up(t.Context(), config.NewSecret(url), fsys, logger, "")
}

// Spec "Subcomando migrate", escenarios "Pendientes" y "Sin pendientes".
func TestUpAppliesPendingThenNothing(t *testing.T) {
	// Escenario: image-contract › Subcomando migrate › Pendientes
	// Escenario: image-contract › Subcomando migrate › Sin pendientes
	url := pgtest.New(t)
	var logs bytes.Buffer

	if err := up(t, url, migrations(), &logs); err != nil {
		t.Fatalf("Up sobre BD vacía: %v", err)
	}
	wantApplied(t, applied(t, url), 1, 2, 3)

	if err := up(t, url, migrations(), &logs); err != nil {
		t.Fatalf("Up sobre BD al día: %v", err)
	}
	wantApplied(t, applied(t, url), 1, 2, 3)

	if n := strings.Count(logs.String(), `"outcome":"ok"`); n != 2 {
		t.Errorf(`[Fin de un proceso] líneas con outcome ok = %d, quiero 2:\n%s`, n, logs.String())
	}
}

// Spec "Subcomando migrate", escenario "Migración rota".
func TestUpBrokenMigrationIsNamed(t *testing.T) {
	// Escenario: image-contract › Subcomando migrate › Migración rota
	url := pgtest.New(t)
	var logs bytes.Buffer
	fsys := fstest.MapFS{
		"00001_a.sql":      sqlFile("CREATE TABLE a (id int PRIMARY KEY);"),
		"00002_broken.sql": sqlFile("CREATE TABL b (id int);"),
	}

	err := up(t, url, fsys, &logs)
	if err == nil {
		t.Fatal("Up con una migración rota = nil, quiero error")
	}
	if !strings.Contains(err.Error(), "00002_broken.sql") {
		t.Errorf("el error no nombra la migración: %v", err)
	}
	wantApplied(t, applied(t, url), 1)
	if !strings.Contains(logs.String(), `"outcome":"error"`) {
		t.Errorf("[Fin de un proceso] falta la línea con outcome error:\n%s", logs.String())
	}
}

// Spec "Un solo migrate a la vez". La primera migración tarda 1 s para que
// los dos Up se solapen de verdad: sin ella, uno termina antes de que el
// otro empiece y el test pasaría también sin cerrojo.
func TestUpConcurrentAppliesOnce(t *testing.T) {
	// Escenario: image-contract › Un solo migrate a la vez › Concurrencia
	url := pgtest.New(t)
	fsys := migrations()
	fsys["00001_a.sql"] = sqlFile("SELECT pg_sleep(1);\nCREATE TABLE a (id int PRIMARY KEY);")
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Go(func() {
			var logs bytes.Buffer
			errs[i] = up(t, url, fsys, &logs)
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("Up concurrente %d: %v", i, err)
		}
	}
	wantApplied(t, applied(t, url), 1, 2, 3)
}

// Spec "Errores sin valores de configuración": una DATABASE_URL no válida
// nunca aparece en el error ni en el log. pgx repite tal cual las cadenas
// clave=valor que no puede leer, con la contraseña incluida.
func TestUpInvalidURLDoesNotLeak(t *testing.T) {
	// Escenario: image-contract › Errores sin valores de configuración › Valor no válido con un secreto
	const password = "PASSW0RD-s3cr3t"
	for _, u := range []string{
		password, // secreto equivocado: la contraseña sola en DATABASE_URL
		"postgres//u:" + password + "@127.0.0.1/x", // errata: faltan los dos puntos
		"postgres://u:" + password + "@[::1/x",
		"postgres://u:" + password + "@127.0.0.1:1/x?connect_timeout=1",
	} {
		var logs bytes.Buffer
		err := migrate.Up(t.Context(), config.NewSecret(u), migrations(), slog.New(slog.NewJSONHandler(&logs, nil)), "")
		if err == nil {
			t.Errorf("Up con una URL no válida = nil, quiero error")
			continue
		}
		if strings.Contains(err.Error(), password) || strings.Contains(logs.String(), password) {
			t.Errorf("la contraseña sale en el error o en el log:\nerror: %v\nlog: %s", err, logs.String())
		}
	}
}
