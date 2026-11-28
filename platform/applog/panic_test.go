package applog_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/platform/applog"
)

// servePanic pasa req por el middleware sobre h y devuelve las líneas de log,
// el texto del log y el valor que el middleware relanza.
func servePanic(t *testing.T, h http.HandlerFunc, req *http.Request) (lns []map[string]any, raw string, relaunched any) {
	t.Helper()
	var buf bytes.Buffer
	logger := applog.New(&buf, "demo", "dev", slog.LevelDebug)
	mux := http.NewServeMux()
	mux.Handle("GET /p", h)
	func() {
		defer func() { relaunched = recover() }()
		applog.Middleware(logger, mux).ServeHTTP(httptest.NewRecorder(), req)
	}()
	raw = buf.String()
	return lines(t, &buf), raw, relaunched
}

func byMsg(lns []map[string]any, msg string) []map[string]any {
	var out []map[string]any
	for _, l := range lns {
		if l["msg"] == msg {
			out = append(out, l)
		}
	}
	return out
}

// Spec "La URL no llega a los logs": el valor de un pánico puede llevar datos
// de la petición; el log guarda solo su tipo.
func TestPanicValueNeverLogged(t *testing.T) {
	// Escenario: image-contract › La URL no llega a los logs › Token en la URL
	h := func(_ http.ResponseWriter, r *http.Request) {
		panic(fmt.Errorf("token %s no válido", r.URL.Query().Get("token")))
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/p?token=SECRETO333", nil)
	lns, raw, _ := servePanic(t, h, req)

	if strings.Contains(raw, "SECRETO") {
		t.Errorf("el log contiene el valor del pánico:\n%s", raw)
	}
	p := byMsg(lns, "panic")
	// fmt.Errorf sin %w devuelve errors.New (go doc fmt.Errorf).
	if len(p) != 1 || p[0]["panic_type"] != "*errors.errorString" {
		t.Errorf("quiero una línea panic con panic_type: %v", p)
	}
	if len(p) == 1 && p[0]["stack"] == nil {
		t.Error("la línea panic no lleva la traza")
	}
}

// Un pánico después de escribir parte de la respuesta se registra como 500
// y ERROR, no con el estado ya escrito: la conexión se corta.
func TestPanicAfterWriteIs500(t *testing.T) {
	h := func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("parcial"))
		panic("boom")
	}
	lns, _, _ := servePanic(t, h, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/p", nil))
	r := byMsg(lns, "request")
	if len(r) != 1 || r[0]["status"] != float64(http.StatusInternalServerError) || r[0]["level"] != "ERROR" {
		t.Errorf("quiero la línea request con 500 y ERROR: %v", r)
	}
}

// http.ErrAbortHandler es la forma prevista de cortar una respuesta
// (go doc net/http.ErrAbortHandler): no es un error de la app, no se
// registra como pánico y se relanza para que net/http corte la conexión.
func TestAbortHandlerIsNotAnError(t *testing.T) {
	h := func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("parcial"))
		panic(http.ErrAbortHandler)
	}
	lns, raw, relaunched := servePanic(t, h, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/p", nil))

	if err, _ := relaunched.(error); !errors.Is(err, http.ErrAbortHandler) {
		t.Errorf("el middleware relanza %v, quiero http.ErrAbortHandler", relaunched)
	}
	if strings.Contains(raw, `"level":"ERROR"`) || len(byMsg(lns, "panic")) != 0 {
		t.Errorf("un corte con ErrAbortHandler no es un error:\n%s", raw)
	}
	r := byMsg(lns, "request")
	if len(r) != 1 || r[0]["status"] != float64(http.StatusOK) {
		t.Fatalf("quiero la línea request con el estado escrito (200): %v", r)
	}
	// Escenario: image-contract › Log de cada petición › Respuesta cortada
	if r[0]["aborted"] != true {
		t.Errorf("aborted = %#v, quiero true: sin él, un corte se lee como un 200 normal", r[0]["aborted"])
	}
}

// Un corte antes de escribir nada no envía ninguna respuesta: el log no
// puede decir 200. Hallazgo 5 de /code-review del 28-11-2026
// (platform-review-fixes).
func TestAbortBeforeWritingLogsNoStatus(t *testing.T) {
	// Escenario: image-contract › Log de cada petición › Corte antes de enviar nada
	h := func(http.ResponseWriter, *http.Request) {
		panic(http.ErrAbortHandler)
	}
	lns, _, _ := servePanic(t, h, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/p", nil))
	r := byMsg(lns, "request")
	if len(r) != 1 {
		t.Fatalf("líneas request = %d, quiero 1", len(r))
	}
	if r[0]["status"] != float64(0) || r[0]["aborted"] != true {
		t.Errorf("status = %v, aborted = %v; quiero 0 (no hubo respuesta) y true", r[0]["status"], r[0]["aborted"])
	}
}
