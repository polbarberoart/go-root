package config_test

import (
	"bytes"
	"encoding/hex"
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

	// Escenario: image-contract › Errores sin valores de configuración › Secreto con cualquier formato
	// Con los verbos que no pasan por String(), fmt imprime los campos del
	// struct (revisión de código del 28-11-2026: %d daba el valor).
	outputs := map[string]string{}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%t", "%o", "%b", "%c", "%U", "%e"} {
		outputs[verb] = fmt.Sprintf(verb, s)
		outputs[verb+" struct"] = fmt.Sprintf(verb, wrapper)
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

	// También codificado: %x y %X darían el secreto en hexadecimal.
	encodings := []string{password, hex.EncodeToString([]byte(password)), strings.ToUpper(hex.EncodeToString([]byte(password)))}
	for via, out := range outputs {
		for _, enc := range encodings {
			if strings.Contains(out, enc) {
				t.Errorf("%s filtra el secreto: %s", via, out)
			}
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
