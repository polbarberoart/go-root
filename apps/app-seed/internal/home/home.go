// Package home es la página de inicio de app-seed: saluda al usuario leído
// de Postgres y trae un fragmento con htmx (spec app-home).
package home

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5"

	"github.com/polbarberoart/go-root/apps/app-seed/internal/queries"
	"github.com/polbarberoart/go-root/apps/app-seed/static"
)

// csp solo permite el propio origen, sin unsafe-inline ni unsafe-eval, y
// prohíbe meter la página en un marco (spec app-home). Sube a platform/
// con el registrador de rutas y el endurecimiento HTTP.
const csp = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// genericName es el saludo cuando no hay ningún usuario en la BD.
const genericName = "mundo"

// Handler atiende la página de inicio y el fragmento del saludo.
type Handler struct {
	q      *queries.Queries
	logger *slog.Logger
	loc    *time.Location
	now    func() time.Time
}

// New prepara los handlers. La hora del fragmento va en hora de Madrid: la
// imagen lleva la base de zonas horarias (-tags timetzdata).
func New(q *queries.Queries, logger *slog.Logger) (*Handler, error) {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return nil, fmt.Errorf("home: zona horaria: %w", err)
	}
	return &Handler{q: q, logger: logger, loc: loc, now: time.Now}, nil
}

// Register añade GET / y GET /greeting al mux, con la CSP.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("GET /{$}", withCSP(http.HandlerFunc(h.home)))
	mux.Handle("GET /greeting", withCSP(http.HandlerFunc(h.greeting)))
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	name, err := h.q.GetFirstUserName(r.Context())
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		name = genericName
	case err != nil:
		h.fail(w, r, "leer el usuario", err)
		return
	}
	h.render(w, r, page(name, "/static/"+static.HTMX))
}

func (h *Handler) greeting(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, greeting(h.now().In(h.loc).Format("15:04:05")))
}

// render escribe la plantilla en un buffer antes de enviarla: si falla, la
// respuesta todavía puede ser un 500 y no media página.
func (h *Handler) render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	var buf bytes.Buffer
	if err := c.Render(r.Context(), &buf); err != nil {
		h.fail(w, r, "generar el HTML", err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}

// fail deja la causa en el log y responde un 500 genérico, sin detalles
// internos.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, what string, err error) {
	h.logger.ErrorContext(r.Context(), "home: "+what, "error", err.Error())
	http.Error(w, "Error interno", http.StatusInternalServerError)
}

func withCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		next.ServeHTTP(w, r)
	})
}
