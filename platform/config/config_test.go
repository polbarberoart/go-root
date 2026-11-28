package config_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/polbarberoart/go-root/platform/config"
)

// lookup simula el entorno con un mapa.
func lookup(env map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := env[k]
		return v, ok
	}
}

func TestValidValues(t *testing.T) {
	e := config.New(lookup(map[string]string{
		"NAME":    "fde",
		"PORT":    "9090",
		"DELAY":   "250ms",
		"APP_ENV": "dev",
	}))

	if got := e.Required("NAME"); got != "fde" {
		t.Errorf("Required = %q", got)
	}
	if got := e.Optional("MISSING", "def"); got != "def" {
		t.Errorf("Optional sin valor = %q, quiero el valor por defecto", got)
	}
	if got := e.Int("PORT", 8080, 1, 65535); got != 9090 {
		t.Errorf("Int = %d", got)
	}
	if got := e.Int("OTHER_PORT", 8080, 1, 65535); got != 8080 {
		t.Errorf("Int sin valor = %d, quiero el valor por defecto", got)
	}
	if got := e.Duration("DELAY", time.Second); got != 250*time.Millisecond {
		t.Errorf("Duration = %v", got)
	}
	if got := e.RequiredOneOf("APP_ENV", "local", "dev", "pro"); got != "dev" {
		t.Errorf("RequiredOneOf = %q", got)
	}
	if got := e.OneOf("LOG_LEVEL", "info", "debug", "info"); got != "info" {
		t.Errorf("OneOf sin valor = %q, quiero el valor por defecto", got)
	}
	if err := e.Err(); err != nil {
		t.Fatalf("Err = %v, quiero nil", err)
	}
}

func TestEmptyCountsAsUnset(t *testing.T) {
	// Escenario: image-contract › Configuración por variables de entorno › Falta una variable obligatoria
	e := config.New(lookup(map[string]string{"NAME": "", "PORT": ""}))
	e.Required("NAME")
	if got := e.Int("PORT", 8080, 1, 65535); got != 8080 {
		t.Errorf("Int vacío = %d, quiero el valor por defecto", got)
	}
	err := e.Err()
	if err == nil || !strings.Contains(err.Error(), "NAME") {
		t.Fatalf("una obligatoria vacía es un error que la nombra; error = %v", err)
	}
}

// Cada error nombra la variable y el motivo, nunca el valor, y todos salen
// juntos en una sola ejecución.
func TestErrorsNameVariablesNotValues(t *testing.T) {
	// Escenario: image-contract › Configuración por variables de entorno › Varias variables mal
	// Escenario: image-contract › Errores sin valores de configuración › Valor no válido con un secreto
	const secretish = "s3cr3t-VALUE"
	e := config.New(lookup(map[string]string{
		"PORT":     secretish,
		"BIG_PORT": "70000",
		"DELAY":    secretish,
		"NEG":      "-1s",
		"APP_ENV":  secretish,
	}))
	e.Required("MISSING")
	e.Int("PORT", 8080, 1, 65535)
	e.Int("BIG_PORT", 8080, 1, 65535)
	e.Duration("DELAY", time.Second)
	e.Duration("NEG", time.Second)
	e.RequiredOneOf("APP_ENV", "local", "dev", "pro")
	e.Secret("TOKEN")

	err := e.Err()
	if err == nil {
		t.Fatal("Err = nil, quiero errores")
	}
	msg := err.Error()
	for _, name := range []string{"MISSING", "PORT", "BIG_PORT", "DELAY", "NEG", "APP_ENV", "TOKEN"} {
		if !strings.Contains(msg, name) {
			t.Errorf("el error no nombra %s:\n%s", name, msg)
		}
	}
	for _, leaked := range []string{secretish, "70000", "-1s"} {
		if strings.Contains(msg, leaked) {
			t.Errorf("el error contiene el valor %q:\n%s", leaked, msg)
		}
	}

	if _, ok := errors.AsType[*config.Error](err); !ok {
		t.Errorf("los errores se pueden inspeccionar como *config.Error")
	}
}
