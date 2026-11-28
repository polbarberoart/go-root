package applog_test

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/polbarberoart/go-root/platform/applog"
)

// serve pasa una petición por el middleware sobre mux y devuelve la
// respuesta y las líneas de log.
func serve(t *testing.T, mux http.Handler, req *http.Request) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	logger := applog.New(&buf, "demo", "dev", slog.LevelInfo)
	rec := httptest.NewRecorder()
	applog.Middleware(logger, mux).ServeHTTP(rec, req)
	return rec, lines(t, &buf)
}

func testMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		applog.SetUser(r.Context(), "u-123")
		w.WriteHeader(http.StatusAccepted)
	})
	mux.HandleFunc("GET /flush", func(w http.ResponseWriter, _ *http.Request) {
		if err := http.NewResponseController(w).Flush(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	mux.HandleFunc("GET /implicit", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func TestRequestLine(t *testing.T) {
	// Escenario: image-contract › Log de cada petición › Petición atendida
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items/42", nil)
	rec, got := serve(t, testMux(), req)

	if len(got) != 1 {
		t.Fatalf("líneas = %d, quiero 1", len(got))
	}
	l := got[0]
	want := map[string]any{
		"msg": "request", "method": "GET", "route": "GET /items/{id}", "status": float64(http.StatusAccepted),
		"user": "u-123", "app": "demo",
	}
	for k, v := range want {
		if l[k] != v {
			t.Errorf("%s = %#v, quiero %#v", k, l[k], v)
		}
	}
	id, _ := l["request_id"].(string)
	if _, err := uuid.Parse(id); err != nil {
		t.Errorf("request_id %q no es un UUID: %v", id, err)
	}
	if rec.Header().Get("X-Request-Id") != id {
		t.Errorf("X-Request-Id = %q, quiero el request_id del log %q", rec.Header().Get("X-Request-Id"), id)
	}
	if _, ok := l["duration_ms"].(float64); !ok {
		t.Errorf("duration_ms = %#v, quiero un número", l["duration_ms"])
	}
}

func TestRequestLineDefaults(t *testing.T) {
	_, got := serve(t, testMux(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/implicit", nil))
	l := got[0]
	if l["status"] != float64(http.StatusOK) {
		t.Errorf("status sin WriteHeader = %v, quiero 200", l["status"])
	}
	if u, ok := l["user"]; !ok || u != "" {
		t.Errorf("user = %#v, quiero presente y vacío", u)
	}
	// Escenario: image-contract › Log de cada petición › Respuesta cortada
	if _, ok := l["aborted"]; ok {
		t.Error("aborted solo aparece en una respuesta cortada")
	}
}

func TestUnmatchedRoute(t *testing.T) {
	// Escenario: image-contract › Log de cada petición › Ruta inexistente
	_, got := serve(t, testMux(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/no/existe", nil))
	if got[0]["route"] != "unmatched" || got[0]["status"] != float64(http.StatusNotFound) {
		t.Errorf("ruta inexistente: route = %v, status = %v", got[0]["route"], got[0]["status"])
	}
}

// El ResponseWriter envuelto no oculta Flush a http.ResponseController.
func TestResponseControllerStillWorks(t *testing.T) {
	rec, _ := serve(t, testMux(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/flush", nil))
	if rec.Code != http.StatusOK || !rec.Flushed {
		t.Errorf("Flush a través del middleware: code = %d, flushed = %v, body = %q", rec.Code, rec.Flushed, rec.Body)
	}
}

// Una librería o un handler de SSE que comprueba w.(http.Flusher) sigue
// pudiendo vaciar la respuesta detrás del middleware (hallazgo de
// /code-review, 25-11-2026).
func TestFlusherAssertion(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sse", func(w http.ResponseWriter, _ *http.Request) {
		f, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "sin Flusher", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte("data: 1\n\n"))
		f.Flush()
	})
	rec, _ := serve(t, mux, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/sse", nil))
	if rec.Code != http.StatusOK || !rec.Flushed {
		t.Errorf("w.(http.Flusher) detrás del middleware: code = %d, flushed = %v, body = %q", rec.Code, rec.Flushed, rec.Body)
	}
}

// Un pánico antes de escribir se registra en JSON y la respuesta es 500. El
// middleware no lo relanza: el handler termina con normalidad para que el 500
// llegue al cliente (TestPanicBeforeWriteReaches500, contra un servidor real).
func TestPanicIsLogged(t *testing.T) {
	var buf bytes.Buffer
	logger := applog.New(&buf, "demo", "dev", slog.LevelInfo)
	w := httptest.NewRecorder()
	func() {
		defer func() {
			if v := recover(); v != nil {
				t.Errorf("el middleware relanza %v; con nada escrito, quiero que termine con normalidad", v)
			}
		}()
		applog.Middleware(logger, testMux()).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/panic", nil))
	}()
	got := lines(t, &buf)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("code = %d, quiero 500", w.Code)
	}
	var sawPanic, sawRequest bool
	for _, l := range got {
		switch l["msg"] {
		case "panic":
			sawPanic = l["level"] == "ERROR" && l["route"] == "GET /panic"
		case "request":
			sawRequest = l["status"] == float64(http.StatusInternalServerError)
		}
	}
	if !sawPanic || !sawRequest {
		t.Errorf("quiero una línea panic (ERROR, con la ruta) y la de request con 500: %v", got)
	}
}

// noFlushWriter es un ResponseWriter que no admite Flush.
type noFlushWriter struct{ h http.Header }

func (w *noFlushWriter) Header() http.Header         { return w.h }
func (w *noFlushWriter) Write(b []byte) (int, error) { return len(b), nil }
func (w *noFlushWriter) WriteHeader(int)             {}

// El error de Flush llega al handler a través del middleware: si el writer
// de debajo no lo admite, http.ResponseController devuelve ErrNotSupported
// (auditoría externa del 28-11-2026, hallazgo 6).
func TestResponseControllerFlushError(t *testing.T) {
	var got error
	h := applog.Middleware(slog.New(slog.NewJSONHandler(io.Discard, nil)), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		got = http.NewResponseController(w).Flush()
	}))
	h.ServeHTTP(&noFlushWriter{h: http.Header{}}, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	if !errors.Is(got, http.ErrNotSupported) {
		t.Errorf("Flush sin soporte = %v; quiero http.ErrNotSupported", got)
	}
}
