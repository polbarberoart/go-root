package config_test

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/polbarberoart/go-root/platform/config"
)

const password = "hunter2-p4ss"

// Un secreto no sale por ninguna de las vías habituales de impresión.
func TestSecretNeverPrinted(t *testing.T) {
	// Escenario: image-contract › Errores sin valores de configuración › Valor no válido con un secreto
	s := config.NewSecret("postgres://app:" + password + "@db/app")
	wrapper := struct{ DB config.Secret }{DB: s}

	outputs := map[string]string{
		"%v":         fmt.Sprintf("%v", s),
		"%+v":        fmt.Sprintf("%+v", s),
		"%q":         fmt.Sprintf("%q", s),
		"%#v":        fmt.Sprintf("%#v", s),
		"%x":         fmt.Sprintf("%x", s),
		"%v struct":  fmt.Sprintf("%v", wrapper),
		"%+v struct": fmt.Sprintf("%+v", wrapper),
		"%#v struct": fmt.Sprintf("%#v", wrapper),
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	logger.Info("config", "db", s, "wrapper", wrapper)
	outputs["slog"] = logBuf.String()

	j, err := json.Marshal(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	outputs["json"] = string(j)

	for via, out := range outputs {
		if strings.Contains(out, password) {
			t.Errorf("%s filtra el secreto: %s", via, out)
		}
	}
	if !strings.Contains(outputs["slog"], "[REDACTED]") {
		t.Errorf("slog debería enseñar [REDACTED]: %s", outputs["slog"])
	}
}

func TestSecretReveal(t *testing.T) {
	e := config.New(lookup(map[string]string{"DATABASE_URL": "postgres://x"}))
	s := e.Secret("DATABASE_URL")
	if err := e.Err(); err != nil {
		t.Fatal(err)
	}
	if s.Reveal() != "postgres://x" {
		t.Error("Reveal devuelve el valor")
	}
}
