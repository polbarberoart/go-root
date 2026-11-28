package applog_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/platform/applog"
)

// Spec "La URL no llega a los logs": un token en la query, en un comodín de
// la ruta, en una ruta inexistente, en el cuerpo o en una cabecera nunca
// aparece en el log, tampoco cuando el handler entra en pánico.
func TestURLNeverLogged(t *testing.T) {
	// Escenario: image-contract › La URL no llega a los logs › Token en la URL
	var buf bytes.Buffer
	logger := applog.New(&buf, "demo", "dev", slog.LevelDebug)
	h := applog.Middleware(logger, testMux())

	reqs := []*http.Request{
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/implicit?token=SECRETO123", nil),
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/items/SECRETO456", nil),
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/no-existe/SECRETO789", nil),
		httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/implicit", strings.NewReader("SECRETO000")),
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/panic?token=SECRETO111", nil),
	}
	reqs[0].Header.Set("Authorization", "Bearer SECRETO222")

	for _, r := range reqs {
		func() {
			defer func() { _ = recover() }()
			h.ServeHTTP(httptest.NewRecorder(), r)
		}()
	}
	if strings.Contains(buf.String(), "SECRETO") {
		t.Errorf("el log contiene datos de la petición:\n%s", buf.String())
	}
	if n := strings.Count(buf.String(), `"msg":"request"`); n != len(reqs) {
		t.Errorf("líneas de request = %d, quiero %d", n, len(reqs))
	}
}
