// Package db abre la conexión de una app con su BD: un pool de pgx a partir
// de DATABASE_URL para las consultas de la app y otro de una sola conexión
// (OpenProbe) para el ping de /readyz.
package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/polbarberoart/go-root/platform/config"
)

// ErrInvalidURL: DATABASE_URL no se puede leer como conexión de Postgres.
// No lleva el error de pgx, que repite el valor que no entiende: si el
// gestor de secretos inyecta el secreto equivocado, ese valor es una
// contraseña.
var ErrInvalidURL = errors.New("DATABASE_URL no es una conexión de Postgres válida (no se muestra el valor)")

// ParseConfig lee DATABASE_URL sin que su valor pueda salir en un error.
func ParseConfig(databaseURL config.Secret) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL.Reveal())
	if err != nil {
		return nil, ErrInvalidURL
	}
	return cfg, nil
}

// Open crea el pool. No conecta todavía: pgx abre las conexiones al primer
// uso, y que la BD responde lo comprueba CheckSchema al arrancar.
func Open(ctx context.Context, databaseURL config.Secret) (*pgxpool.Pool, error) {
	cfg, err := ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: crear el pool: %w", err)
	}
	return pool, nil
}

// OpenProbe crea el pool de una sola conexión que usa /readyz. Va aparte del
// de la app porque Pool.Ping primero espera una conexión libre (go doc
// pgxpool.Pool.Ping, pgx v5.11.0): con el pool de la app lleno, /readyz daría
// 503 con la BD sana y el balanceador sacaría a la vez todas las instancias
// cargadas. Como Open, no conecta hasta el primer uso.
func OpenProbe(ctx context.Context, databaseURL config.Secret) (*pgxpool.Pool, error) {
	cfg, err := ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 1
	// Los mínimos de DATABASE_URL (pool_min_conns, pool_min_idle_conns) son
	// para el pool de la app: aquí dejarían un mínimo mayor que el máximo y
	// conexiones abiertas en reposo que la sonda no necesita.
	cfg.MinConns = 0
	cfg.MinIdleConns = 0
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: crear el pool de /readyz: %w", err)
	}
	return pool, nil
}
