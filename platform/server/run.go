package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"

	"github.com/polbarberoart/go-root/platform/applog"
)

// Run sirve app en :Port hasta recibir SIGTERM o SIGINT (o hasta que ctx
// termine) y entonces apaga en dos tiempos (spec image-contract, "Apagado
// ordenado"):
//
//  1. /readyz pasa a 503 y el servidor sigue atendiendo durante
//     ShutdownDelay, para que el balanceador deje de mandar tráfico.
//  2. Deja de aceptar conexiones y espera a las peticiones en curso hasta
//     ShutdownTimeout.
//
// Devuelve nil si todo terminó a tiempo y un error si no; el main sale con
// código distinto de cero en ese caso. /healthz y /readyz van delante de
// app, y todo pasa por el log de petición de applog.
func Run(ctx context.Context, logger *slog.Logger, o Options, app http.Handler) error {
	if err := o.validate(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	defer stop()
	// Tras la primera señal se deja de capturar: una segunda termina el
	// proceso en el acto (comportamiento por defecto de Go), sin esperar a
	// ShutdownDelay ni a ShutdownTimeout.
	go func() {
		<-ctx.Done()
		stop()
	}()

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", fmt.Sprintf(":%d", o.Port))
	if err != nil {
		return fmt.Errorf("server: escuchar en el puerto %d: %w", o.Port, err)
	}
	return serve(ctx, ln, logger, o, app)
}

// dispatch manda /healthz y /readyz a su mux y el resto a app, con la misma
// petición. No monta app bajo un patrón "/" de otro mux: ese mux rellenaría
// r.Pattern con "/" y, si app copia la petición antes de su propio mux, el
// log registraría "/" en todas sus rutas.
//
// Las dos rutas son de la plataforma con cualquier método: se mira la ruta
// y no el patrón, porque con otro método mux.Handler devuelve su 405 con el
// patrón vacío y la petición acabaría en la app, que podría casarla con una
// ruta comodín (auditoría externa del 28-11-2026, hallazgo 14). Su mux
// responde 405 a lo que no sea GET o HEAD. La ruta se limpia antes de
// comparar: una forma no canónica (/x/../readyz) va también a su mux, que
// redirige a la limpia, y no a la app (revisión de código del 28-11-2026).
func dispatch(hc *health, app http.Handler) http.Handler {
	mux := http.NewServeMux()
	hc.register(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p := path.Clean(r.URL.Path); p == healthzPath || p == readyzPath {
			mux.ServeHTTP(w, r)
			return
		}
		app.ServeHTTP(w, r)
	})
}

func serve(ctx context.Context, ln net.Listener, logger *slog.Logger, o Options, app http.Handler) error {
	hc := newHealth(o.Ready, o.Timeouts.ReadyCheck, logger)
	srv := newHTTPServer(o, applog.Middleware(logger, dispatch(hc, app)), logger)

	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	logger.InfoContext(ctx, "listening", "addr", ln.Addr().String())

	select {
	case err := <-served:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}

	// El contexto ya está cancelado: el apagado usa uno propio que conserva
	// sus valores.
	shutdownCtx := context.WithoutCancel(ctx)
	logger.InfoContext(shutdownCtx, "shutting down",
		"delay_ms", o.ShutdownDelay.Milliseconds(), "timeout_ms", o.ShutdownTimeout.Milliseconds())
	hc.draining.Store(true)
	// Sin keep-alive durante el drenaje: cada respuesta cierra su conexión
	// y el cliente abre otra, que el balanceador manda a otra instancia.
	srv.SetKeepAlivesEnabled(false)

	timer := time.NewTimer(o.ShutdownDelay)
	select {
	case <-timer.C:
	case err := <-served:
		timer.Stop()
		return fmt.Errorf("server: %w", err)
	}

	tctx, cancel := context.WithTimeout(shutdownCtx, o.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(tctx); err != nil {
		_ = srv.Close()
		logger.ErrorContext(shutdownCtx, "shutdown incomplete: requests cut", "error", err.Error())
		return fmt.Errorf("server: el drenaje no terminó en %v: %w", o.ShutdownTimeout, err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: %w", err)
	}
	logger.InfoContext(shutdownCtx, "stopped")
	return nil
}
