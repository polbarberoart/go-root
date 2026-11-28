// Package server arranca el servidor HTTP de una app según el contrato de la
// imagen: escucha en PORT con tiempos máximos, sirve /healthz y /readyz y, al
// recibir SIGTERM, pasa /readyz a 503, drena las peticiones y termina.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Timeouts son los tiempos máximos del servidor. Ninguno puede ser cero.
type Timeouts struct {
	ReadHeader time.Duration // hasta tener las cabeceras (contra clientes lentos)
	Read       time.Duration // petición completa, cuerpo incluido
	Write      time.Duration // desde el final de las cabeceras hasta escribir la respuesta
	Idle       time.Duration // conexión keep-alive sin peticiones
	ReadyCheck time.Duration // comprobación de /readyz (ping a la BD)
}

// DefaultTimeouts son los valores del contrato (spec image-contract,
// "Tiempos máximos de conexión").
var DefaultTimeouts = Timeouts{
	ReadHeader: 5 * time.Second,
	Read:       30 * time.Second,
	Write:      60 * time.Second,
	Idle:       120 * time.Second,
	ReadyCheck: time.Second,
}

// Options configura Run.
type Options struct {
	Port int // PORT

	// ShutdownDelay es el tiempo que, tras SIGTERM, el servidor sigue
	// atendiendo con /readyz en 503; ShutdownTimeout, el plazo para
	// terminar las peticiones en curso (spec image-contract, "Apagado ordenado").
	ShutdownDelay   time.Duration
	ShutdownTimeout time.Duration

	Timeouts Timeouts

	// Ready dice si la app puede recibir tráfico (en una app, el ping a la
	// BD). Solo la BD: una integración externa caída no saca la app del
	// tráfico.
	Ready func(context.Context) error
}

func (o Options) validate() error {
	var errs []error
	positive := func(name string, d time.Duration) {
		if d <= 0 {
			errs = append(errs, fmt.Errorf("server: %s tiene que ser mayor que cero", name))
		}
	}
	positive("Timeouts.ReadHeader", o.Timeouts.ReadHeader)
	positive("Timeouts.Read", o.Timeouts.Read)
	positive("Timeouts.Write", o.Timeouts.Write)
	positive("Timeouts.Idle", o.Timeouts.Idle)
	positive("Timeouts.ReadyCheck", o.Timeouts.ReadyCheck)
	positive("ShutdownDelay", o.ShutdownDelay)
	positive("ShutdownTimeout", o.ShutdownTimeout)
	if o.Port < 0 || o.Port > 65535 {
		errs = append(errs, errors.New("server: Port fuera de rango (0-65535)"))
	}
	if o.Ready == nil {
		errs = append(errs, errors.New("server: Ready es obligatoria"))
	}
	return errors.Join(errs...)
}

// newHTTPServer aplica los tiempos máximos y manda los errores internos de
// net/http al logger JSON, nunca en texto a stderr.
func newHTTPServer(o Options, h http.Handler, logger *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", o.Port),
		Handler:           h,
		ReadHeaderTimeout: o.Timeouts.ReadHeader,
		ReadTimeout:       o.Timeouts.Read,
		WriteTimeout:      o.Timeouts.Write,
		IdleTimeout:       o.Timeouts.Idle,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}
}
