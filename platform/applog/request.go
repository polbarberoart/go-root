package applog

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync/atomic"
	"time"
	"uuid"
)

// unmatched es la ruta de las peticiones que no casan con ningún patrón
// (404, 405): nunca se registra la URL pedida.
const unmatched = "unmatched"

type ctxKey struct{}

// requestInfo vive en el contexto de cada petición.
type requestInfo struct {
	id    string
	user  atomic.Pointer[string]
	route atomic.Pointer[string]
}

// SetUser fija el usuario de la línea de log de la petición. Recibe el id
// seudonimizado, nunca el email ni el nombre. Lo llamará la auth OIDC, que
// está en el alcance de la base (docs/base/decisiones.md, sección 2).
func SetUser(ctx context.Context, pseudonymousID string) {
	if ri, ok := ctx.Value(ctxKey{}).(*requestInfo); ok {
		ri.user.Store(&pseudonymousID)
	}
}

// SetRoute fija el campo route de la línea de log de la petición. Recibe
// siempre r.Pattern, el patrón con el que se registró la ruta, nunca
// r.URL.Path: la URL no llega a los logs (spec "La URL no llega a los
// logs"). Hace falta cuando un middleware de la app copia la petición
// (r.WithContext) antes de su ServeMux, porque entonces el patrón que
// rellena el mux no vuelve al middleware de log. Lo llamará el registrador
// de rutas (pendiente de construir: docs/base/seguridad.md) en cada handler, no el código de
// cada app.
// Un patrón vacío se ignora: no borra la ruta que ya hubiera.
func SetRoute(ctx context.Context, pattern string) {
	if pattern == "" {
		return
	}
	if ri, ok := ctx.Value(ctxKey{}).(*requestInfo); ok {
		ri.route.Store(&pattern)
	}
}

// Middleware escribe una línea por petición con request_id, method, route,
// status, duration_ms y user.
// Nunca registra la URL, la query, las cabeceras ni el cuerpo: route es el
// patrón de ServeMux. Si next es el ServeMux, o le pasa la misma petición,
// el patrón se lee de r.Pattern; si algo por medio copia la petición, la
// ruta tiene que guardarlo con SetRoute o se registra unmatched.
func Middleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ri := &requestInfo{id: uuid.NewV7().String()}
		w.Header().Set("X-Request-Id", ri.id)

		// ServeMux rellena Pattern en la petición que recibe: se lee de r2,
		// no de r.
		r2 := r.WithContext(context.WithValue(r.Context(), ctxKey{}, ri))
		rec := &recorder{ResponseWriter: w}

		defer func() {
			v := recover()
			if v == nil {
				logRequest(logger, r2, ri, rec.statusOr200(), time.Since(start), false)
				return
			}
			// ErrAbortHandler es la forma prevista de cortar una respuesta
			// (go doc net/http.ErrAbortHandler), no un error: net/http
			// tampoco lo registra. Se relanza el valor exacto y nunca v:
			// net/http solo calla ErrAbortHandler si es ese valor
			// (server.go:1960 en Go 1.27.4, err != ErrAbortHandler), y uno
			// envuelto acabaría en su log con su texto y la traza.
			if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				// rec.status y no statusOr200: si no se escribió nada, net/http
				// corta sin enviar respuesta y el log registra 0, no 200.
				logRequest(logger, r2, ri, rec.status, time.Since(start), true)
				panic(http.ErrAbortHandler)
			}
			// Solo el tipo del valor: su texto puede llevar datos de la
			// petición (un token, un id), que nunca van al log.
			logger.ErrorContext(r2.Context(), "panic",
				"request_id", ri.id, "route", route(r2, ri),
				"panic_type", fmt.Sprintf("%T", v), "stack", string(debug.Stack()))
			// 500 aunque ya se hubiera escrito otro estado.
			logRequest(logger, r2, ri, http.StatusInternalServerError, time.Since(start), false)
			if rec.status == 0 {
				// Nada escrito todavía: el 500 se responde y el handler
				// termina con normalidad, para que net/http vacíe el buffer
				// (finishRequest, server.go:2168). Con un pánico, cerraría
				// la conexión sin enviarlo.
				http.Error(rec, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			// La respuesta ya había empezado y no se puede cambiar el
			// estado: se corta la conexión sin que net/http escriba nada en
			// su log.
			panic(http.ErrAbortHandler)
		}()
		next.ServeHTTP(rec, r2)
	})
}

// route: el patrón guardado con SetRoute; si no hay, el que rellenó el
// ServeMux en la petición que el middleware le pasó; si tampoco, unmatched.
func route(r *http.Request, ri *requestInfo) string {
	if p := ri.route.Load(); p != nil {
		return *p
	}
	if r.Pattern == "" {
		return unmatched
	}
	return r.Pattern
}

// aborted marca una respuesta cortada a propósito con http.ErrAbortHandler:
// sin el campo, el corte se leería como una petición normal con su estado.
func logRequest(logger *slog.Logger, r *http.Request, ri *requestInfo, status int, d time.Duration, aborted bool) {
	user := ""
	if u := ri.user.Load(); u != nil {
		user = *u
	}
	attrs := []slog.Attr{
		slog.String("request_id", ri.id),
		slog.String("method", r.Method),
		slog.String("route", route(r, ri)),
		slog.Int("status", status),
		slog.Float64("duration_ms", float64(d.Microseconds())/1000),
		slog.String("user", user),
	}
	if aborted {
		attrs = append(attrs, slog.Bool("aborted", true))
	}
	level := slog.LevelInfo
	if status >= http.StatusInternalServerError {
		level = slog.LevelError
	}
	logger.LogAttrs(r.Context(), level, "request", attrs...)
}

// recorder captura el código de estado. Unwrap deja que
// http.ResponseController llegue al ResponseWriter original (Flush,
// SetWriteDeadline…).
type recorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader guarda el primer estado final. Un 1xx distinto de 101 no lo es:
// net/http lo envía y sigue esperando el definitivo (server.go:1223 en
// Go 1.27.4).
func (rw *recorder) WriteHeader(code int) {
	informational := code >= 100 && code <= 199 && code != http.StatusSwitchingProtocols
	if rw.status == 0 && !informational {
		rw.status = code
	}
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *recorder) Write(b []byte) (int, error) {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	return rw.ResponseWriter.Write(b)
}

func (rw *recorder) Unwrap() http.ResponseWriter { return rw.ResponseWriter }

// Flush mantiene http.Flusher para el código que lo comprueba con una
// aserción de tipo (librerías, SSE), que Unwrap no cubre. Si el writer de
// debajo no lo admite, no hace nada, como net/http. Hijack y ReadFrom no se
// exponen hasta que una app los necesite: http.ResponseController llega a
// ellos por Unwrap.
func (rw *recorder) Flush() { _ = rw.FlushError() }

// FlushError es lo que llama http.ResponseController.Flush antes que Flush:
// sin él, el error del writer de debajo (ErrNotSupported, una conexión
// cerrada) se perdería y el handler recibiría nil (auditoría externa del
// 28-11-2026, hallazgo 6).
func (rw *recorder) FlushError() error {
	if rw.status == 0 {
		rw.status = http.StatusOK
	}
	return http.NewResponseController(rw.ResponseWriter).Flush()
}

func (rw *recorder) statusOr200() int {
	if rw.status == 0 {
		return http.StatusOK
	}
	return rw.status
}
