package static_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/apps/app-seed/static"
)

// Escenario: app-home › htmx servido por la app con su versión fijada › Fichero servido
func TestServesHTMX(t *testing.T) {
	mux := http.NewServeMux()
	static.Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/static/"+static.HTMX, nil))
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("estado = %d; se esperaba 200", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("Content-Type = %q; se esperaba text/javascript", ct)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	want, err := static.FS.ReadFile(static.HTMX)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("el cuerpo no es el fichero de htmx fijado")
	}
}

// Solo se sirve htmx: ni el manifiesto ni un listado del directorio.
// Escenario: app-home › htmx servido por la app con su versión fijada › Nada más bajo static
func TestServesOnlyHTMX(t *testing.T) {
	mux := http.NewServeMux()
	static.Register(mux)
	for _, target := range []string{"/static/", "/static/htmx.json", "/static/embed.go"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: estado = %d; se esperaba 404", target, rec.Code)
		}
	}
}
