// Package config lee y valida la configuración de una app, que llega solo por
// variables de entorno (contrato de la imagen).
//
// Un Env acumula los errores de todas las lecturas para que una sola
// ejecución los enseñe todos. Los errores nombran la variable y el motivo,
// nunca su valor: el valor puede ser un secreto.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Error es el error de una variable concreta.
type Error struct {
	Name   string // nombre de la variable
	Reason string // motivo, sin el valor
}

func (e *Error) Error() string {
	return fmt.Sprintf("config: %s: %s", e.Name, e.Reason)
}

// Env lee variables de entorno y acumula los errores de validación.
type Env struct {
	lookup func(string) (string, bool)
	errs   []error
}

// FromEnviron lee del entorno del proceso.
func FromEnviron() *Env {
	return New(os.LookupEnv)
}

// New lee de lookup; sirve para los tests.
func New(lookup func(string) (string, bool)) *Env {
	return &Env{lookup: lookup}
}

// Err devuelve todos los errores acumulados, unidos, o nil.
func (e *Env) Err() error {
	return errors.Join(e.errs...)
}

// get devuelve el valor de name; un valor vacío cuenta como ausente.
func (e *Env) get(name string) (string, bool) {
	v, ok := e.lookup(name)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func (e *Env) fail(name, reason string) {
	e.errs = append(e.errs, &Error{Name: name, Reason: reason})
}

// Required devuelve el valor de una variable obligatoria.
func (e *Env) Required(name string) string {
	v, ok := e.get(name)
	if !ok {
		e.fail(name, "obligatoria y no está definida")
	}
	return v
}

// Optional devuelve el valor de name o def si no está definida.
func (e *Env) Optional(name, def string) string {
	if v, ok := e.get(name); ok {
		return v
	}
	return def
}

// Int devuelve un entero entre lo y hi, o def si no está definida.
func (e *Env) Int(name string, def, lo, hi int) int {
	v, ok := e.get(name)
	if !ok {
		return def
	}
	// El error de strconv incluye el valor: no se envuelve.
	n, err := strconv.Atoi(v)
	if err != nil {
		e.fail(name, "no es un entero")
		return def
	}
	if n < lo || n > hi {
		e.fail(name, fmt.Sprintf("fuera de rango (%d-%d)", lo, hi))
		return def
	}
	return n
}

// Duration devuelve una duración positiva (formato de time.ParseDuration,
// por ejemplo "250ms" o "7s"), o def si no está definida.
func (e *Env) Duration(name string, def time.Duration) time.Duration {
	v, ok := e.get(name)
	if !ok {
		return def
	}
	// El error de time.ParseDuration incluye el valor: no se envuelve.
	d, err := time.ParseDuration(v)
	if err != nil {
		e.fail(name, `no es una duración (por ejemplo "250ms" o "7s")`)
		return def
	}
	if d <= 0 {
		e.fail(name, "tiene que ser mayor que cero")
		return def
	}
	return d
}

// RequiredOneOf devuelve el valor de una variable obligatoria que solo
// admite los valores de allowed.
func (e *Env) RequiredOneOf(name string, allowed ...string) string {
	v, ok := e.get(name)
	if !ok {
		e.fail(name, "obligatoria y no está definida; valores admitidos: "+strings.Join(allowed, ", "))
		return ""
	}
	return e.checkOneOf(name, v, "", allowed)
}

// OneOf devuelve el valor de name, que solo admite los valores de allowed,
// o def si no está definida.
func (e *Env) OneOf(name, def string, allowed ...string) string {
	v, ok := e.get(name)
	if !ok {
		return def
	}
	return e.checkOneOf(name, v, def, allowed)
}

func (e *Env) checkOneOf(name, v, def string, allowed []string) string {
	if !slices.Contains(allowed, v) {
		// Los valores admitidos son públicos; el recibido no se enseña.
		e.fail(name, "valor no admitido; valores admitidos: "+strings.Join(allowed, ", "))
		return def
	}
	return v
}
