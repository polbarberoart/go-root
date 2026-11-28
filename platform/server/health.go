package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"
)

// health sirve /healthz y /readyz. Son rutas públicas sin datos internos:
// el cuerpo nunca lleva la causa de un fallo, que va al log.
type health struct {
	ready    func(context.Context) error
	timeout  time.Duration
	logger   *slog.Logger
	draining atomic.Bool
}

func newHealth(ready func(context.Context) error, timeout time.Duration, logger *slog.Logger) *health {
	return &health{ready: ready, timeout: timeout, logger: logger}
}

// Rutas de salud de la plataforma: dispatch las aparta de la app.
const (
	healthzPath = "/healthz"
	readyzPath  = "/readyz"
)

func (h *health) register(mux *http.ServeMux) {
	mux.HandleFunc("GET "+healthzPath, h.healthz)
	mux.HandleFunc("GET "+readyzPath, h.readyz)
}

// healthz: el proceso vive. No toca nada externo.
func (h *health) healthz(w http.ResponseWriter, _ *http.Request) {
	reply(w, http.StatusOK, "ok")
}

// readyz: no se está drenando y la BD responde dentro de su tiempo máximo.
func (h *health) readyz(w http.ResponseWriter, r *http.Request) {
	if h.draining.Load() {
		reply(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()
	if err := h.ready(ctx); err != nil {
		h.logger.WarnContext(r.Context(), "readyz failed", "error", err.Error())
		reply(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	reply(w, http.StatusOK, "ok")
}

func reply(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body + "\n"))
}
