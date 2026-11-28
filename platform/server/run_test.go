package server

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/polbarberoart/go-root/platform/applog"
)

// syncBuffer es un bytes.Buffer seguro para los logs que escriben varias
// goroutines.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type running struct {
	base   string
	cancel context.CancelFunc // simula SIGTERM
	done   chan error
	logs   *syncBuffer
}

// start arranca serve en un puerto libre con app detrás.
func start(t *testing.T, o Options, app http.Handler) *running {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	r := &running{base: "http://" + ln.Addr().String(), cancel: cancel, done: make(chan error, 1), logs: &syncBuffer{}}
	logger := slog.New(slog.NewJSONHandler(r.logs, nil))
	go func() { r.done <- serve(ctx, ln, logger, o, app) }()
	return r
}

func (r *running) get(t *testing.T, path string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, r.base+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func (r *running) wait(t *testing.T, within time.Duration) error {
	t.Helper()
	select {
	case err := <-r.done:
		return err
	case <-time.After(within):
		t.Fatalf("serve no terminó en %v", within)
		return nil
	}
}

// waitStarted espera a que /slow reciba la petición, con un plazo: si no
// llega, el test falla con un mensaje en vez de colgarse.
func waitStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("la petición a /slow no llegó al handler en 5 s")
	}
}

// slowApp responde a /slow tras d o al cerrarse release. Si started no es
// nil, avisa por él al recibir la petición: los tests de apagado esperan
// ese aviso en vez de dormir (auditoría externa del 28-11-2026, hallazgo
// 18).
func slowApp(d time.Duration, release <-chan struct{}, started chan<- struct{}) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, _ *http.Request) {
		if started != nil {
			started <- struct{}{}
		}
		select {
		case <-time.After(d):
		case <-release:
		}
		_, _ = w.Write([]byte("done"))
	})
	return mux
}

// Spec "Apagado ordenado": la petición en curso termina, /readyz da 503
// durante el drenaje y serve devuelve nil.
func TestGracefulShutdown(t *testing.T) {
	// Escenario: image-contract › Apagado ordenado › Petición en curso
	// Escenario: image-contract › Apagado ordenado › Readyz durante el drenaje
	o := validOptions()
	o.ShutdownDelay = 300 * time.Millisecond
	o.ShutdownTimeout = 2 * time.Second
	started := make(chan struct{}, 1)
	r := start(t, o, slowApp(400*time.Millisecond, nil, started))

	if code, _ := r.get(t, "/readyz"); code != http.StatusOK {
		t.Fatalf("/readyz antes de SIGTERM = %d", code)
	}

	slow := make(chan string, 1)
	go func() {
		code, body := r.get(t, "/slow")
		slow <- strings.Join([]string{http.StatusText(code), body}, " ")
	}()
	waitStarted(t, started)
	r.cancel()

	// El drenaje empieza al procesar la cancelación, en otra goroutine: se
	// espera el 503 dentro de ShutdownDelay, en vez de dormir a ciegas.
	deadline := time.Now().Add(o.ShutdownDelay)
	code := 0
	for time.Now().Before(deadline) {
		if code, _ = r.get(t, "/readyz"); code == http.StatusServiceUnavailable {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if code != http.StatusServiceUnavailable {
		t.Errorf("/readyz durante el drenaje = %d, quiero 503", code)
	}
	if got := <-slow; got != "OK done" {
		t.Errorf("petición en curso = %q, quiero OK done", got)
	}
	if err := r.wait(t, 3*time.Second); err != nil {
		t.Errorf("serve = %v, quiero nil", err)
	}
	for _, msg := range []string{`"msg":"listening"`, `"msg":"shutting down"`, `"msg":"stopped"`} {
		if !strings.Contains(r.logs.String(), msg) {
			t.Errorf("falta %s en el log:\n%s", msg, r.logs)
		}
	}
}

// Spec "Apagado ordenado", plazo vencido: serve devuelve error y lo registra.
func TestShutdownTimeout(t *testing.T) {
	// Escenario: image-contract › Apagado ordenado › Plazo vencido
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	o := validOptions()
	o.ShutdownDelay = 10 * time.Millisecond
	o.ShutdownTimeout = 100 * time.Millisecond
	started := make(chan struct{}, 1)
	r := start(t, o, slowApp(time.Hour, release, started))

	go func() {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, r.base+"/slow", nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
		}
	}()
	waitStarted(t, started)
	r.cancel()

	if err := r.wait(t, 2*time.Second); err == nil {
		t.Error("serve = nil, quiero un error por el plazo vencido")
	}
	if !strings.Contains(r.logs.String(), `"level":"ERROR"`) {
		t.Errorf("quiero un log de error:\n%s", r.logs)
	}
}

// Las rutas de la app pasan por el middleware de log con su patrón.
func TestAppRoutesAreLogged(t *testing.T) {
	// Escenario: image-contract › Log de cada petición › Petición atendida
	o := validOptions()
	o.ShutdownDelay = 10 * time.Millisecond
	r := start(t, o, slowApp(0, nil, nil))
	r.get(t, "/slow")
	r.get(t, "/no-existe")
	logs := r.logs.String()
	if !strings.Contains(logs, `"route":"GET /slow"`) || !strings.Contains(logs, `"route":"unmatched"`) {
		t.Errorf("quiero las rutas de la app con su patrón y unmatched:\n%s", logs)
	}
	r.cancel()
	if err := r.wait(t, 5*time.Second); err != nil {
		t.Errorf("serve = %v, quiero nil", err)
	}
}

// Durante el drenaje el servidor no mantiene las conexiones keep-alive: cada
// respuesta lleva Connection: close y el cliente abre una conexión nueva,
// que el balanceador manda a otra instancia (hallazgo de /code-review,
// 25-11-2026).
func TestNoKeepAliveWhileDraining(t *testing.T) {
	o := validOptions()
	o.ShutdownDelay = 500 * time.Millisecond
	r := start(t, o, slowApp(0, nil, nil))
	closeAfter := func() bool {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, r.base+"/healthz", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.Close
	}
	if closeAfter() {
		t.Error("antes del drenaje: Connection: close, quiero keep-alive")
	}
	r.cancel()
	time.Sleep(50 * time.Millisecond)
	if !closeAfter() {
		t.Error("durante el drenaje: sin Connection: close")
	}
	_ = r.wait(t, 5*time.Second)
}

// wrappedApp es el mux de una app envuelto en un middleware que copia la
// petición (r.WithContext), como harán auth o CSRF. Con setRoute, el handler
// guarda su patrón con applog.SetRoute, como hará el registrador de rutas.
func wrappedApp(setRoute bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if setRoute {
			applog.SetRoute(r.Context(), r.Pattern)
		}
		_, _ = w.Write([]byte("ok"))
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r.WithContext(r.Context()))
	})
}

// requestRoutes devuelve el campo route de cada línea "request" del log.
func requestRoutes(t *testing.T, logs string) []string {
	t.Helper()
	var routes []string
	for line := range strings.Lines(logs) {
		var l struct {
			Msg   string `json:"msg"`
			Route string `json:"route"`
		}
		if err := json.Unmarshal([]byte(line), &l); err != nil {
			t.Fatalf("línea de log no es JSON: %q", line)
		}
		if l.Msg == "request" {
			routes = append(routes, l.Route)
		}
	}
	return routes
}

// Spec "Log de cada petición": con la app envuelta en un middleware, route
// nunca es "/" (el punto de montaje): es el patrón si la app lo guarda con
// applog.SetRoute y unmatched si no.
func TestRouteWithWrappedApp(t *testing.T) {
	// Escenario: image-contract › Log de cada petición › Petición atendida
	// Escenario: image-contract › Log de cada petición › Ruta inexistente
	// Escenario: image-contract › Log de cada petición › App envuelta en un middleware
	for _, tc := range []struct {
		name     string
		setRoute bool
		want     []string
	}{
		{"sin SetRoute", false, []string{"unmatched", "unmatched"}},
		{"con SetRoute", true, []string{"GET /items/{id}", "unmatched"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := validOptions()
			o.ShutdownDelay = 10 * time.Millisecond
			r := start(t, o, wrappedApp(tc.setRoute))
			if code, _ := r.get(t, "/items/42"); code != http.StatusOK {
				t.Errorf("/items/42 = %d, quiero 200", code)
			}
			if code, _ := r.get(t, "/no-existe"); code != http.StatusNotFound {
				t.Errorf("/no-existe = %d, quiero 404", code)
			}
			r.cancel()
			_ = r.wait(t, 5*time.Second)
			if got := requestRoutes(t, r.logs.String()); !slices.Equal(got, tc.want) {
				t.Errorf("route = %q, quiero %q", got, tc.want)
			}
		})
	}
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	err := Run(t.Context(), slog.New(slog.DiscardHandler), Options{}, http.NotFoundHandler())
	if err == nil || !strings.Contains(err.Error(), "Ready") {
		t.Errorf("Run con opciones vacías = %v, quiero el error de validación", err)
	}
}

// /healthz y /readyz son de la plataforma con cualquier método: un POST
// no llega a la app, aunque esta tenga una ruta comodín que lo casaría
// (auditoría externa del 28-11-2026, hallazgo 14).
// Escenario: image-contract › Salud del proceso › Otro método
func TestHealthRoutesOtherMethod(t *testing.T) {
	// Una app sin ServeMux que atiende cualquier petición: el caso peor de
	// una ruta comodín, y sin la redirección a la ruta limpia de ServeMux.
	var appCalled atomic.Bool
	app := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		appCalled.Store(true)
	})
	o := validOptions()
	o.ShutdownDelay = 10 * time.Millisecond
	o.ShutdownTimeout = time.Second
	r := start(t, o, app)
	// Sin keep-alive: el cliente compartido puede dejar una conexión sin
	// petición, que Shutdown espera hasta 5 s (docs/base/verificacion.md).
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for _, path := range []string{"/healthz", "/readyz"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, r.base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, quiero 405", path, resp.StatusCode)
		}
	}
	// Una forma no canónica de la ruta tampoco llega a la app: el mux de
	// salud la redirige a la limpia (revisión de código del 28-11-2026).
	noRedirect := &http.Client{
		Transport:     client.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	for path, want := range map[string]string{"//healthz": "/healthz", "/x/../readyz": "/readyz"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, r.base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := noRedirect.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode/100 != 3 || resp.Header.Get("Location") != want {
			t.Errorf("GET %s = %d, Location %q; quiero una redirección a %s", path, resp.StatusCode, resp.Header.Get("Location"), want)
		}
	}
	if appCalled.Load() {
		t.Error("una petición a una ruta de salud llegó a la app")
	}
	r.cancel()
	if err := r.wait(t, 5*time.Second); err != nil {
		t.Errorf("serve = %v, quiero nil", err)
	}
}
