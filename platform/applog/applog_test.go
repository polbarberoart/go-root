package applog_test

import (
	"bufio"
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"testing"

	"github.com/polbarberoart/go-root/platform/applog"
)

// lines decodifica cada línea de buf como un objeto JSON.
func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(buf)
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("línea que no es JSON: %q: %v", sc.Text(), err)
		}
		out = append(out, m)
	}
	return out
}

func TestFixedFields(t *testing.T) {
	// Escenario: image-contract › Logs JSON con campos fijos › Arranque
	var buf bytes.Buffer
	logger := applog.New(&buf, "demo", "dev", slog.LevelInfo)
	logger.Info("arrancado", "port", 8080)
	logger.Debug("no sale: por debajo del nivel")

	got := lines(t, &buf)
	if len(got) != 1 {
		t.Fatalf("líneas = %d, quiero 1 (debug filtrado)", len(got))
	}
	l := got[0]
	want := map[string]any{"msg": "arrancado", "level": "INFO", "app": "demo", "version": applog.Version(), "env": "dev"}
	for k, v := range want {
		if l[k] != v {
			t.Errorf("%s = %v, quiero %v", k, l[k], v)
		}
	}
	if _, ok := l["time"]; !ok {
		t.Error("falta time")
	}
}

func TestVersionDefault(t *testing.T) {
	// Escenario: image-contract › Logs JSON con campos fijos › Arranque
	// Sin -ldflags, la versión es "dev".
	if applog.Version() != "dev" {
		t.Errorf("Version() = %q, quiero dev", applog.Version())
	}
}

func TestParseLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		"debug": slog.LevelDebug, "info": slog.LevelInfo, "warn": slog.LevelWarn, "error": slog.LevelError,
	} {
		got, err := applog.ParseLevel(in)
		if err != nil || got != want {
			t.Errorf("ParseLevel(%q) = %v, %v", in, got, err)
		}
	}
	// Solo en minúsculas, como APP_ENV: config.OneOf ya rechaza el resto, y
	// ParseLevel no puede aceptar lo que la configuración no admite.
	for _, in := range []string{"verbose", "INFO", "Debug"} {
		if _, err := applog.ParseLevel(in); err == nil {
			t.Errorf("ParseLevel(%q) sin error, quiero error", in)
		}
	}
}
