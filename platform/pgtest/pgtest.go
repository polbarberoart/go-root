// Package pgtest da a cada test de integración su propia BD vacía en el
// Postgres real (el del compose en local y en la CI), y la borra al acabar.
// Solo lo importan tests: nunca entra en el binario de una app.
package pgtest

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// defaultAdminURL es el Postgres del docker-compose.yml: credenciales de
// desarrollo, públicas en el compose y solo en 127.0.0.1.
const defaultAdminURL = "postgres://dev:dev@127.0.0.1:5432/goroot?sslmode=disable" //nolint:gosec // G101: credenciales de desarrollo del compose, públicas y solo locales

const timeout = 10 * time.Second

// AdminURL es la conexión con la que se crean y borran las BD de test:
// TEST_DATABASE_URL o, si no está, el Postgres del compose.
func AdminURL() string {
	return cmp.Or(os.Getenv("TEST_DATABASE_URL"), defaultAdminURL)
}

// New crea una BD vacía con nombre aleatorio, programa su borrado al
// terminar el test y devuelve su URL. Si no hay Postgres, el test falla
// pidiendo `task db:up`: nunca se salta en silencio.
func New(t testing.TB) string {
	t.Helper()
	admin := AdminURL()
	// Antes de conectar o crear nada: la URL de la BD de test se construye
	// cambiando la ruta, y eso solo vale con una URL. El formato key=value
	// de libpq lo acepta pgx, pero net/url lo lee como una ruta relativa.
	// El error no lleva el valor ni el de url.Parse, que lo repite: puede
	// llevar una contraseña.
	u, err := url.Parse(admin)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatalf("pgtest: TEST_DATABASE_URL tiene que ser una URL postgres:// o postgresql:// (no se muestra el valor)")
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()

	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		t.Fatalf("pgtest: Postgres no responde (TEST_DATABASE_URL o el compose); ejecuta `task db:up`: %v", err)
	}
	name := "test_" + randomSuffix()
	ident := pgx.Identifier{name}.Sanitize()
	// CREATE y DROP DATABASE no admiten transacción: se ejecutan sueltos.
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+ident); err != nil {
		_ = conn.Close(ctx)
		t.Fatalf("pgtest: crear la BD %s: %v", name, err)
	}
	_ = conn.Close(ctx)

	t.Cleanup(func() {
		// t.Context() ya está cancelado durante el Cleanup.
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		conn, err := pgx.Connect(ctx, admin)
		if err != nil {
			t.Errorf("pgtest: borrar la BD %s: %v", name, err)
			return
		}
		defer func() { _ = conn.Close(ctx) }()
		// FORCE cierra las conexiones que el test haya dejado abiertas.
		if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+ident+" WITH (FORCE)"); err != nil {
			t.Errorf("pgtest: borrar la BD %s: %v", name, err)
		}
	})

	u.Path = "/" + name
	// pgx da preferencia a dbname o database de la query sobre la ruta: se
	// quitan para que la conexión llegue siempre a la BD de test.
	q := u.Query()
	q.Del("dbname")
	q.Del("database")
	u.RawQuery = q.Encode()
	return u.String()
}

func randomSuffix() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read nunca devuelve error (go doc crypto/rand.Read)
	return hex.EncodeToString(b)
}
