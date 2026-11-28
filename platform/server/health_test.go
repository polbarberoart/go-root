package server

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	// Escenario: image-contract › Salud del proceso › BD caída
	// /healthz no llama a Ready: responde aunque la BD esté caída.
	hc := newHealth(func(context.Context) error { return errors.New("bd caída") }, time.Second, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	hc.register(mux)

	rec := get(t, mux, "/healthz")
	if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Errorf("/healthz = %d %q, quiero 200 ok", rec.Code, rec.Body)
	}
}

func TestReadyz(t *testing.T) {
	// Escenario: image-contract › Disponibilidad para recibir tráfico › Lista
	// Escenario: image-contract › Disponibilidad para recibir tráfico › BD caída
	const cause = "dial tcp 10.0.0.5:5432: connection refused"
	cases := []struct {
		name  string
		ready func(context.Context) error
		drain bool
		want  int
	}{
		{"lista", func(context.Context) error { return nil }, false, http.StatusOK},
		{"bd caída", func(context.Context) error { return errors.New(cause) }, false, http.StatusServiceUnavailable},
		{"bd colgada", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, false, http.StatusServiceUnavailable},
		{"drenando", func(context.Context) error { return nil }, true, http.StatusServiceUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			hc := newHealth(c.ready, 100*time.Millisecond, slog.New(slog.NewJSONHandler(&logBuf, nil)))
			hc.draining.Store(c.drain)
			mux := http.NewServeMux()
			hc.register(mux)

			start := time.Now()
			rec := get(t, mux, "/readyz")
			if rec.Code != c.want {
				t.Errorf("code = %d, quiero %d", rec.Code, c.want)
			}
			if time.Since(start) > time.Second {
				t.Errorf("tardó %v: la comprobación no respeta su tiempo máximo", time.Since(start))
			}
			if body := rec.Body.String(); strings.Contains(body, "5432") || strings.Contains(body, "refused") {
				t.Errorf("el cuerpo enseña la causa: %q", body)
			}
			if c.name == "bd caída" && !strings.Contains(logBuf.String(), "refused") {
				t.Errorf("la causa tiene que ir al log: %q", logBuf.String())
			}
		})
	}
}

func TestHealthNoCache(t *testing.T) {
	hc := newHealth(func(context.Context) error { return nil }, time.Second, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	hc.register(mux)
	for _, p := range []string{"/healthz", "/readyz"} {
		if cc := get(t, mux, p).Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s: Cache-Control = %q, quiero no-store", p, cc)
		}
	}
}
