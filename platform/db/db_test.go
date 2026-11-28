//go:build integration

package db_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/db"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

func TestOpenAndPing(t *testing.T) {
	// Escenario: image-contract › Disponibilidad para recibir tráfico › Lista
	pool, err := db.Open(t.Context(), config.NewSecret(pgtest.New(t)))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(t.Context()); err != nil {
		t.Errorf("Ping con la BD arriba: %v", err)
	}
}

// Spec "Disponibilidad para recibir tráfico", escenario "BD caída": el ping
// falla dentro del tiempo máximo de /readyz (1 s).
func TestPingWithDatabaseDown(t *testing.T) {
	// Escenario: image-contract › Disponibilidad para recibir tráfico › BD caída
	pool, err := db.Open(t.Context(), config.NewSecret("postgres://nadie@127.0.0.1:1/nada"))
	if err != nil {
		t.Fatalf("Open no conecta al abrir: no debería fallar con la BD caída: %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	start := time.Now()
	if err := pool.Ping(ctx); err == nil {
		t.Error("Ping con la BD caída = nil, quiero error")
	}
	if d := time.Since(start); d > 1500*time.Millisecond {
		t.Errorf("Ping tardó %v, quiero dentro del tiempo máximo (1 s)", d)
	}
}

// Spec "Disponibilidad para recibir tráfico": con todas las conexiones del
// pool de la app ocupadas (app con carga, BD sana), el ping de /readyz
// responde dentro de su tiempo máximo porque usa su propio pool.
func TestProbePingWithAppPoolExhausted(t *testing.T) {
	// Escenario: image-contract › Disponibilidad para recibir tráfico › Pool de la app lleno
	url := config.NewSecret(pgtest.New(t))
	app, err := db.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	for range app.Config().MaxConns {
		c, err := app.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Release()
	}

	probe, err := db.OpenProbe(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	if got := probe.Config().MaxConns; got != 1 {
		t.Errorf("MaxConns del pool de /readyz = %d, quiero 1", got)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := probe.Ping(ctx); err != nil {
		t.Errorf("Ping de /readyz con el pool de la app lleno: %v", err)
	}
}

// Los mínimos de DATABASE_URL son para el pool de la app: el de /readyz no
// los hereda (pendiente de fde-platform, docs/soluciones.md, línea 36).
func TestProbeIgnoresMinConnsFromURL(t *testing.T) {
	// Escenario: image-contract › Disponibilidad para recibir tráfico › Mínimo de conexiones en DATABASE_URL
	url := config.NewSecret(pgtest.New(t) + "&pool_min_conns=2&pool_min_idle_conns=2")
	probe, err := db.OpenProbe(t.Context(), url)
	if err != nil {
		t.Fatalf("OpenProbe con mínimos en la URL: %v", err)
	}
	defer probe.Close()
	if c := probe.Config(); c.MinConns != 0 || c.MinIdleConns != 0 || c.MaxConns != 1 {
		t.Errorf("pool de /readyz: MinConns = %d, MinIdleConns = %d, MaxConns = %d; quiero 0, 0 y 1",
			c.MinConns, c.MinIdleConns, c.MaxConns)
	}

	// Varias sondas a la vez: cada una dentro del tiempo máximo de /readyz.
	errs := make(chan error, 5)
	for range cap(errs) {
		go func() {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			errs <- probe.Ping(ctx)
		}()
	}
	for range cap(errs) {
		if err := <-errs; err != nil {
			t.Errorf("Ping simultáneo de /readyz: %v", err)
		}
	}
}

// Spec "Errores sin valores de configuración".
func TestInvalidURLDoesNotLeak(t *testing.T) {
	// Escenario: image-contract › Errores sin valores de configuración › Valor no válido con un secreto
	const password = "PASSW0RD-s3cr3t"
	for _, u := range []string{
		password, // secreto equivocado inyectado en DATABASE_URL
		"postgres://u:" + password + "@[::1/x",
	} {
		_, err := db.Open(t.Context(), config.NewSecret(u))
		if !errors.Is(err, db.ErrInvalidURL) {
			t.Errorf("Open con URL no válida = %v, quiero db.ErrInvalidURL", err)
		}
		if err != nil && strings.Contains(err.Error(), password) {
			t.Errorf("la contraseña sale en el error: %v", err)
		}
	}
}
