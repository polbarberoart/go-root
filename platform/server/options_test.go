package server

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func validOptions() Options {
	return Options{
		Port:            8080,
		ShutdownDelay:   2 * time.Second,
		ShutdownTimeout: 7 * time.Second,
		Timeouts:        DefaultTimeouts,
		Ready:           func(context.Context) error { return nil },
	}
}

func TestOptionsValidate(t *testing.T) {
	// Escenario: image-contract › Tiempos máximos de conexión › Cliente lento
	if err := validOptions().validate(); err != nil {
		t.Fatalf("opciones por defecto: %v", err)
	}

	cases := map[string]func(*Options){
		"ReadHeader":      func(o *Options) { o.Timeouts.ReadHeader = 0 },
		"Read":            func(o *Options) { o.Timeouts.Read = 0 },
		"Write":           func(o *Options) { o.Timeouts.Write = 0 },
		"Idle":            func(o *Options) { o.Timeouts.Idle = 0 },
		"ReadyCheck":      func(o *Options) { o.Timeouts.ReadyCheck = 0 },
		"ShutdownDelay":   func(o *Options) { o.ShutdownDelay = 0 },
		"ShutdownTimeout": func(o *Options) { o.ShutdownTimeout = -time.Second },
		"Port":            func(o *Options) { o.Port = 70000 },
		"Ready":           func(o *Options) { o.Ready = nil },
	}
	for field, mutate := range cases {
		t.Run(field, func(t *testing.T) {
			o := validOptions()
			mutate(&o)
			err := o.validate()
			if err == nil || !strings.Contains(err.Error(), field) {
				t.Errorf("con %s no válido, error = %v; quiero un error que lo nombre", field, err)
			}
		})
	}
}

// Spec "Tiempos máximos de conexión": un cliente que no termina las
// cabeceras ve la conexión cerrada.
func TestSlowClientIsDisconnected(t *testing.T) {
	// Escenario: image-contract › Tiempos máximos de conexión › Cliente lento
	o := validOptions()
	o.Timeouts.ReadHeader = 100 * time.Millisecond
	srv := newHTTPServer(o, http.NotFoundHandler(), slog.New(slog.DiscardHandler))

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Write([]byte("GET / HTTP/1.1\r\nHost: x\r\n")); err != nil { // sin la línea vacía final
		t.Fatal(err)
	}

	// Si el servidor no corta, el plazo de lectura del test salta antes.
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	start := time.Now()
	_, err = io.ReadAll(conn)
	if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() {
		t.Fatalf("el servidor no cerró la conexión en %v", time.Since(start))
	}
	if time.Since(start) > time.Second {
		t.Errorf("cerró en %v, quiero cerca de ReadHeader (100ms)", time.Since(start))
	}
}

// El servidor lleva los cuatro tiempos máximos de Options, y los errores
// internos de net/http salen como JSON por el logger, nunca en texto a
// stderr (auditoría externa del 28-11-2026, hallazgo 8).
// Escenario: image-contract › Tiempos máximos de conexión › Cliente lento
// Escenario: image-contract › Logs JSON con campos fijos › Arranque
func TestNewHTTPServerTimeoutsAndErrorLog(t *testing.T) {
	o := validOptions()
	o.Timeouts = Timeouts{ReadHeader: 1 * time.Second, Read: 2 * time.Second, Write: 3 * time.Second, Idle: 4 * time.Second, ReadyCheck: time.Second}
	var logs strings.Builder
	srv := newHTTPServer(o, http.NotFoundHandler(), slog.New(slog.NewJSONHandler(&logs, nil)))
	for _, c := range []struct {
		name      string
		got, want time.Duration
	}{
		{"ReadHeaderTimeout", srv.ReadHeaderTimeout, 1 * time.Second},
		{"ReadTimeout", srv.ReadTimeout, 2 * time.Second},
		{"WriteTimeout", srv.WriteTimeout, 3 * time.Second},
		{"IdleTimeout", srv.IdleTimeout, 4 * time.Second},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, quiero %v", c.name, c.got, c.want)
		}
	}
	if srv.ErrorLog == nil {
		t.Fatal("ErrorLog = nil: net/http escribiría en texto a stderr")
	}
	srv.ErrorLog.Print("http: TLS handshake error")
	var line map[string]any
	if err := json.Unmarshal([]byte(logs.String()), &line); err != nil {
		t.Fatalf("ErrorLog no escribe JSON: %v\n%s", err, logs.String())
	}
	if line["level"] != "ERROR" {
		t.Errorf("nivel = %v, quiero ERROR", line["level"])
	}
}
