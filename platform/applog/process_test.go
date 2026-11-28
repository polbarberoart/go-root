package applog_test

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/polbarberoart/go-root/platform/applog"
)

func TestProcessFinished(t *testing.T) {
	// Escenario: image-contract › Fin de un proceso › Migrate termina
	cases := []struct {
		err         error
		wantOutcome string
		wantLevel   string
	}{
		{nil, "ok", "INFO"},
		{errors.New("falló la migración 00002"), "error", "ERROR"},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		logger := applog.New(&buf, "demo", "dev", slog.LevelInfo)
		applog.ProcessFinished(t.Context(), logger, "migrate", time.Now().Add(-1500*time.Millisecond), c.err)

		got := lines(t, &buf)
		if len(got) != 1 {
			t.Fatalf("líneas = %d, quiero 1", len(got))
		}
		l := got[0]
		if l["msg"] != "process finished" || l["process"] != "migrate" || l["outcome"] != c.wantOutcome || l["level"] != c.wantLevel {
			t.Errorf("línea = %v; quiero process=migrate outcome=%s level=%s", l, c.wantOutcome, c.wantLevel)
		}
		if d, _ := l["duration_ms"].(float64); d < 1500 {
			t.Errorf("duration_ms = %v, quiero ≥ 1500", l["duration_ms"])
		}
		if c.err != nil && l["error"] != c.err.Error() {
			t.Errorf("error = %v, quiero %q", l["error"], c.err)
		}
	}
}
