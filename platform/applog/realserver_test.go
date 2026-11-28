package applog_test

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/platform/applog"
)

// Estos tests usan un servidor HTTP de verdad: lo que hace net/http con un
// pánico (su log, el buffer sin vaciar, el corte) y con un 1xx no lo
// reproduce httptest.ResponseRecorder (docs/base/verificacion.md).

// realServer arranca h detrás del middleware. Devuelve el servidor, el log de
// la app y el log de errores de net/http. Los buffers se leen solo después de
// ts.Close(), que espera a que terminen las peticiones en curso
// (go doc net/http/httptest.Server.Close).
func realServer(t *testing.T, h http.Handler) (ts *httptest.Server, appLog, httpLog *bytes.Buffer) {
	t.Helper()
	appLog, httpLog = new(bytes.Buffer), new(bytes.Buffer)
	ts = httptest.NewUnstartedServer(applog.Middleware(applog.New(appLog, "demo", "dev", slog.LevelInfo), h))
	ts.Config.ErrorLog = log.New(httpLog, "", 0)
	ts.Start()
	t.Cleanup(ts.Close)
	return ts, appLog, httpLog
}

func get(t *testing.T, ts *httptest.Server, path string) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	return ts.Client().Do(req)
}

// net/http solo calla el valor exacto de ErrAbortHandler (server.go:1960 en
// Go 1.27.4, err != ErrAbortHandler): uno envuelto pasa errors.Is, y si el
// middleware lo relanzara tal cual, net/http escribiría su texto (con datos
// de la petición) y la traza en su log.
func TestWrappedAbortHandlerDoesNotLeak(t *testing.T) {
	// Escenario: image-contract › La URL no llega a los logs › Token en la URL
	mux := http.NewServeMux()
	mux.HandleFunc("GET /p", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("parcial"))
		panic(fmt.Errorf("corte con token %s: %w", r.URL.Query().Get("token"), http.ErrAbortHandler))
	})
	ts, appLog, httpLog := realServer(t, mux)

	if resp, err := get(t, ts, "/p?token=SECRETO444"); err == nil {
		_ = resp.Body.Close()
	}
	ts.Close()

	if strings.Contains(appLog.String(), "SECRETO") || strings.Contains(httpLog.String(), "SECRETO") {
		t.Errorf("el token llega a un log:\napp: %s\nnet/http: %s", appLog, httpLog)
	}
	if httpLog.Len() != 0 {
		t.Errorf("net/http ha escrito en su log:\n%s", httpLog)
	}
	// La petición llegó al handler: sin esto, un fallo de conexión dejaría
	// los dos logs vacíos y el test pasaría sin probar nada (auditoría
	// externa del 28-11-2026, hallazgo 7).
	if !strings.Contains(appLog.String(), `"route":"GET /p"`) || !strings.Contains(appLog.String(), `"aborted":true`) {
		t.Errorf("falta la línea de la petición cortada en el log de la app:\n%s", appLog)
	}
}

// Un pánico antes de escribir nada termina en un 500 que llega al cliente.
// Si el middleware relanzara ErrAbortHandler, net/http cerraría la conexión
// antes de finishRequest (server.go:2168), sin vaciar el buffer: el cliente
// vería EOF en vez del 500.
func TestPanicBeforeWriteReaches500(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /p", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	ts, appLog, httpLog := realServer(t, mux)

	resp, err := get(t, ts, "/p")
	if err != nil {
		t.Fatalf("el cliente no recibe respuesta: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatalf("leyendo el cuerpo: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError || string(body) != "Internal Server Error\n" {
		t.Errorf("respuesta = %d %q, quiero 500 \"Internal Server Error\\n\"", resp.StatusCode, body)
	}
	if resp.Header.Get("X-Request-Id") == "" {
		t.Error("el 500 no lleva X-Request-Id")
	}
	ts.Close()

	if httpLog.Len() != 0 {
		t.Errorf("net/http ha escrito en su log:\n%s", httpLog)
	}
	lns := lines(t, appLog)
	if len(byMsg(lns, "panic")) != 1 {
		t.Errorf("quiero una línea panic: %v", lns)
	}
	if r := byMsg(lns, "request"); len(r) != 1 || r[0]["status"] != float64(http.StatusInternalServerError) {
		t.Errorf("quiero la línea request con 500: %v", r)
	}
}

// Un pánico después de enviar parte de la respuesta no puede cambiar el
// estado: la conexión se corta, el cliente ve el cuerpo incompleto y el log
// registra 500. net/http no escribe nada en su log.
func TestPanicAfterFlushCutsTheResponse(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /p", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("parcial"))
		_ = http.NewResponseController(w).Flush()
		panic("boom")
	})
	ts, appLog, httpLog := realServer(t, mux)

	resp, err := get(t, ts, "/p")
	if err != nil {
		t.Fatalf("las cabeceras ya se habían enviado y el cliente no las recibe: %v", err)
	}
	_, err = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err == nil {
		t.Error("el cliente lee el cuerpo completo; quiero la respuesta cortada")
	}
	ts.Close()

	if httpLog.Len() != 0 {
		t.Errorf("net/http ha escrito en su log:\n%s", httpLog)
	}
	if r := byMsg(lines(t, appLog), "request"); len(r) != 1 || r[0]["status"] != float64(http.StatusInternalServerError) {
		t.Errorf("quiero la línea request con 500: %v", r)
	}
}

// Un 1xx distinto de 101 no es la respuesta final (server.go:1223): el log
// registra el estado que llega después.
func TestInformationalStatusIsNotFinal(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /p", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusEarlyHints)
		w.WriteHeader(http.StatusCreated)
	})
	ts, appLog, _ := realServer(t, mux)

	resp, err := get(t, ts, "/p")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	ts.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("el cliente recibe %d, quiero 201", resp.StatusCode)
	}
	if r := byMsg(lines(t, appLog), "request"); len(r) != 1 || r[0]["status"] != float64(http.StatusCreated) {
		t.Errorf("quiero la línea request con 201, no el 103: %v", r)
	}
}

// SetRoute con un patrón vacío no borra la ruta: se ignora y queda la que
// rellenó el ServeMux.
func TestSetRouteIgnoresEmptyPattern(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /x", func(w http.ResponseWriter, r *http.Request) {
		applog.SetRoute(r.Context(), "")
		w.WriteHeader(http.StatusNoContent)
	})
	_, got := serve(t, mux, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/x", nil))
	if len(got) != 1 || got[0]["route"] != "GET /x" {
		t.Errorf("route = %v, quiero \"GET /x\"", got)
	}
}
