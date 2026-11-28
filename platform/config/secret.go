package config

import (
	"fmt"
	"log/slog"
)

const redacted = "[REDACTED]"

// Secret guarda un valor que nunca debe salir en un log, un error ni la
// salida de un comando. Se imprime como [REDACTED] con slog, JSON y
// cualquier verbo de fmt, y solo se lee con Reveal.
//
// El valor va dentro de una función y no en un string: si un Secret es un
// campo no exportado de otro struct, fmt no puede llamar a sus métodos y
// recorre sus campos por reflexión; de una función solo imprime la
// dirección (auditoría externa del 28-11-2026, hallazgo 1).
//
// Por eso Secret no admite == y reflect.DeepEqual nunca da iguales dos
// Secret: un test compara lo que devuelve Reveal. Un puntero a un struct
// con el string sí se podría comparar, pero filtra: fmt imprime lo
// apuntado con los verbos que no encajan con el tipo (%s, %q, %t…;
// comprobado con TestSecretNeverPrinted, revisión de código del
// 28-11-2026).
type Secret struct {
	reveal func() string
}

// NewSecret envuelve un valor; sirve para los tests y para secretos que no
// llegan por el entorno.
func NewSecret(v string) Secret {
	return Secret{reveal: func() string { return v }}
}

// Reveal devuelve el valor. Cada llamada es un uso explícito del secreto.
// El valor cero de Secret da "".
func (s Secret) Reveal() string {
	if s.reveal == nil {
		return ""
	}
	return s.reveal()
}

// String implementa fmt.Stringer.
func (Secret) String() string { return redacted }

// Format implementa fmt.Formatter: cada verbo de fmt (también %#v, %d, %t,
// %o…, que no pasan por String y harían que fmt imprimiera el campo
// interno) da [REDACTED] con ese verbo. Por eso no hace falta GoString: fmt
// llama a Format antes que a GoString.
func (Secret) Format(f fmt.State, verb rune) {
	_, _ = fmt.Fprintf(f, fmt.FormatString(f, verb), redacted)
}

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
	return NewSecret(v)
}
