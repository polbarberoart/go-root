package config

import "log/slog"

const redacted = "[REDACTED]"

// Secret guarda un valor que nunca debe salir en un log, un error ni la
// salida de un comando. Se imprime como [REDACTED] con slog, fmt (%v, %+v,
// %s, %q, %#v) y JSON, y solo se lee con Reveal.
type Secret struct {
	value string
}

// NewSecret envuelve un valor; sirve para los tests y para secretos que no
// llegan por el entorno.
func NewSecret(v string) Secret {
	return Secret{value: v}
}

// Reveal devuelve el valor. Cada llamada es un uso explícito del secreto.
func (s Secret) Reveal() string {
	return s.value
}

// String implementa fmt.Stringer.
func (Secret) String() string { return redacted }

// GoString implementa fmt.GoStringer (%#v).
func (Secret) GoString() string { return redacted }

// LogValue implementa slog.LogValuer.
func (Secret) LogValue() slog.Value { return slog.StringValue(redacted) }

// MarshalText cubre encoding/json y cualquier codificador de texto.
func (Secret) MarshalText() ([]byte, error) { return []byte(redacted), nil }

// Secret devuelve el valor de una variable obligatoria que es un secreto.
func (e *Env) Secret(name string) Secret {
	v, ok := e.get(name)
	if !ok {
		e.fail(name, "obligatoria y no está definida")
	}
	return Secret{value: v}
}
