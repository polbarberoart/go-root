//go:build integration

package home_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/polbarberoart/go-root/apps/app-seed/db/migrations"
	"github.com/polbarberoart/go-root/apps/app-seed/internal/home"
	"github.com/polbarberoart/go-root/apps/app-seed/internal/queries"
	"github.com/polbarberoart/go-root/apps/app-seed/static"
	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

// La CSP que exige la spec app-home, entera: un cambio en ella tiene que
// verse en este test.
const wantCSP = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// setup migra una BD nueva, ejecuta prepare (puede ser nil) y devuelve el
// mux con las rutas de home, el pool, el buffer del log y el handler.
func setup(t *testing.T, prepare string) (*http.ServeMux, *pgxpool.Pool, *bytes.Buffer, *home.Handler) {
	t.Helper()
	url := pgtest.New(t)
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	if err := migrate.Up(t.Context(), config.NewSecret(url), migrations.FS, logger, ""); err != nil {
		t.Fatalf("migrate.Up: %v", err)
	}
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if prepare != "" {
		if _, err := pool.Exec(t.Context(), prepare); err != nil {
			t.Fatal(err)
		}
	}
	h := home.New(queries.New(pool), logger)
	mux := http.NewServeMux()
	h.Register(mux)
	return mux, pool, &logs, h
}

// get pide target y devuelve la respuesta grabada: con el recorder no hay
// cuerpo que cerrar.
func get(t *testing.T, h http.Handler, target string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
	return rec, rec.Body.String()
}

func wantHTML(t *testing.T, res *httptest.ResponseRecorder) {
	t.Helper()
	if res.Code != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba 200", res.Code)
	}
	if ct := res.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q; se esperaba text/html", ct)
	}
}

// Escenario: app-home › Saludo al usuario de la BD › Con usuario
func TestHomeGreetsUser(t *testing.T) {
	mux, _, _, _ := setup(t, "")
	res, body := get(t, mux, "/")
	wantHTML(t, res)
	if !strings.Contains(body, "Hola, Ada Seed") {
		t.Errorf("la página no saluda a Ada Seed:\n%s", body)
	}
}

// Escenario: app-home › Saludo al usuario de la BD › Sin usuarios
func TestHomeWithoutUsers(t *testing.T) {
	mux, _, _, _ := setup(t, "DELETE FROM users")
	res, body := get(t, mux, "/")
	wantHTML(t, res)
	if !strings.Contains(body, "Hola, mundo") {
		t.Errorf("sin usuarios, se esperaba el saludo genérico:\n%s", body)
	}
}

// Escenario: app-home › Saludo al usuario de la BD › Nombre con HTML
func TestHomeEscapesName(t *testing.T) {
	mux, _, _, _ := setup(t, "UPDATE users SET name = '<script>alert(1)</script>'")
	res, body := get(t, mux, "/")
	wantHTML(t, res)
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Errorf("el nombre llega sin escapar:\n%s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("no aparece el nombre escapado como texto:\n%s", body)
	}
}

// Escenario: app-home › Saludo al usuario de la BD › BD caída
func TestHomeDatabaseDown(t *testing.T) {
	mux, pool, logs, _ := setup(t, "")
	pool.Close()
	res, body := get(t, mux, "/")
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("estado = %d; se esperaba 500", res.Code)
	}
	if strings.Contains(strings.ToLower(body), "pool") || strings.Contains(body, "closed") {
		t.Errorf("el cuerpo lleva la causa interna: %q", body)
	}
	if !strings.Contains(logs.String(), "closed") {
		t.Errorf("la causa no quedó en el log: %q", logs.String())
	}
}

// Escenario: app-home › Fragmento con htmx › Fragmento
func TestGreetingFragment(t *testing.T) {
	mux, _, _, h := setup(t, "")
	// 23:30:05 a una hora de UTC: el fragmento tiene que decir 22:30:05 UTC,
	// sea cual sea la zona del proceso. FixedZone no necesita la base de
	// zonas horarias.
	h.SetNow(func() time.Time {
		return time.Date(2026, 11, 28, 23, 30, 5, 0, time.FixedZone("UTC+1", 3600))
	})
	res, body := get(t, mux, "/greeting")
	wantHTML(t, res)
	if strings.Contains(strings.ToLower(body), "<html") || strings.Contains(strings.ToLower(body), "<head") {
		t.Errorf("/greeting tiene que ser un fragmento, sin <html> ni <head>:\n%s", body)
	}
	if !strings.Contains(body, "servidor") {
		t.Errorf("el fragmento no lleva el saludo del servidor:\n%s", body)
	}
	if !strings.Contains(body, "22:30:05 UTC") {
		t.Errorf("el fragmento no lleva la hora del servidor en UTC (22:30:05 UTC):\n%s", body)
	}
}

// Escenario: app-home › Fragmento con htmx › Botón conectado
func TestHomeLoadsHTMXAndButton(t *testing.T) {
	mux, _, _, _ := setup(t, "")
	_, body := get(t, mux, "/")
	src := `src="/static/` + static.HTMX + `"`
	if !strings.Contains(body, src) {
		t.Errorf("la página no carga htmx desde la propia app (%s):\n%s", src, body)
	}
	if !strings.Contains(body, `hx-get="/greeting"`) {
		t.Errorf("la página no tiene un elemento que pida /greeting con htmx:\n%s", body)
	}
	for _, forbidden := range []string{"hx-on", "js:", "javascript:", "<script>"} {
		if strings.Contains(body, forbidden) {
			t.Errorf("la página lleva %q, que exigiría relajar la CSP", forbidden)
		}
	}
}

// Escenario: app-home › CSP estricta › Cabecera en la página
// Escenario: app-home › CSP estricta › Cabecera en el fragmento
func TestCSP(t *testing.T) {
	mux, _, _, _ := setup(t, "")
	for _, target := range []string{"/", "/greeting"} {
		res, _ := get(t, mux, target)
		if got := res.Header().Get("Content-Security-Policy"); got != wantCSP {
			t.Errorf("%s: Content-Security-Policy = %q; se esperaba %q", target, got, wantCSP)
		}
	}
}
