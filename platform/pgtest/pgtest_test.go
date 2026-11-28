//go:build integration

package pgtest_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/polbarberoart/go-root/platform/pgtest"
)

func connect(t *testing.T, url string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatalf("conectar: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.WithoutCancel(t.Context())) })
	return conn
}

func TestNewCreatesEmptyDatabaseAndDropsIt(t *testing.T) {
	var name string
	t.Run("crear", func(t *testing.T) {
		url := pgtest.New(t)
		conn := connect(t, url)
		if err := conn.QueryRow(t.Context(), "SELECT current_database()").Scan(&name); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(name, "test_") {
			t.Errorf("nombre = %q, quiero el prefijo test_", name)
		}
		var tables int
		if err := conn.QueryRow(t.Context(),
			"SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'").Scan(&tables); err != nil {
			t.Fatal(err)
		}
		if tables != 0 {
			t.Errorf("la BD nueva tiene %d tablas, quiero 0", tables)
		}
		// Una conexión que sigue abierta al acabar no impide el borrado.
	})

	admin := connect(t, pgtest.AdminURL())
	var exists bool
	if err := admin.QueryRow(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Errorf("la BD %s sigue existiendo después del test", name)
	}
}

// fakeTB captura el Fatalf de New sin terminar el test real.
type fakeTB struct {
	testing.TB
	ctx context.Context
	msg string
}

type fatal struct{}

func (f *fakeTB) Helper()                  {}
func (f *fakeTB) Context() context.Context { return f.ctx }
func (f *fakeTB) Cleanup(func())           {}
func (f *fakeTB) Fatalf(format string, args ...any) {
	f.msg = fmt.Sprintf(format, args...)
	panic(fatal{})
}

func TestNewWithoutPostgresAsksForDBUp(t *testing.T) {
	t.Setenv("TEST_DATABASE_URL", "postgres://nadie@127.0.0.1:1/nada?connect_timeout=2")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	f := &fakeTB{TB: t, ctx: ctx}

	func() {
		defer func() {
			if v := recover(); v != nil {
				if _, ok := v.(fatal); !ok {
					panic(v)
				}
			}
		}()
		pgtest.New(f)
	}()
	if !strings.Contains(f.msg, "task db:up") {
		t.Errorf("sin Postgres, el error tiene que pedir task db:up; mensaje = %q", f.msg)
	}
}

// TEST_DATABASE_URL en formato key=value: pgx lo acepta, pero la URL de la BD
// de test no se puede construir con net/url (devolvía "/test_…", sin host ni
// usuario). New la rechaza antes de conectar, sin enseñar el valor, que
// puede llevar una contraseña (hallazgo de /code-review, 25-11-2026).
func TestNewRejectsNonURL(t *testing.T) {
	t.Setenv("TEST_DATABASE_URL", "host=127.0.0.1 port=1 user=nadie password=SECRETO444 dbname=nada connect_timeout=2")
	f := &fakeTB{TB: t, ctx: t.Context()}

	func() {
		defer func() {
			if v := recover(); v != nil {
				if _, ok := v.(fatal); !ok {
					panic(v)
				}
			}
		}()
		pgtest.New(f)
	}()
	if !strings.Contains(f.msg, "postgres://") {
		t.Errorf("quiero un error que pida una URL postgres://; mensaje = %q", f.msg)
	}
	if strings.Contains(f.msg, "SECRETO444") {
		t.Errorf("el error enseña el valor: %q", f.msg)
	}
}

// pgx da preferencia a dbname (o database) de la query sobre la ruta de la
// URL: si TEST_DATABASE_URL lo lleva, la BD de test no puede heredarlo.
// Hallazgo 3 de /code-review del 28-11-2026 (platform-review-fixes).
func TestNewIgnoresDBNameInQuery(t *testing.T) {
	for _, key := range []string{"dbname", "database"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("TEST_DATABASE_URL", pgtest.AdminURL()+"&"+key+"=goroot")
			var name string
			if err := connect(t, pgtest.New(t)).QueryRow(t.Context(), "SELECT current_database()").Scan(&name); err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(name, "test_") {
				t.Errorf("con %s=goroot en TEST_DATABASE_URL, la conexión llega a %q; quiero la BD de test (test_…)", key, name)
			}
		})
	}
}
