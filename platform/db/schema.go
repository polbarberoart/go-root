package db

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var (
	// ErrNotMigrated: la BD no tiene la tabla de versiones de goose.
	ErrNotMigrated = errors.New("BD sin migrar: ejecuta migrate antes de serve")
	// ErrBehind: a la BD le falta alguna migración que lleva el binario.
	ErrBehind = errors.New("faltan migraciones en la BD: ejecuta migrate antes de serve")
)

// versionTable es la tabla de versiones de goose (su nombre por defecto).
const versionTable = "goose_db_version"

// CheckSchema decide, sin escribir nada, si serve puede arrancar con estas
// migrations (las del binario):
//
//   - sin tabla de versiones: ErrNotMigrated;
//   - le falta alguna migración del binario: ErrBehind;
//   - igual: nil;
//   - por delante (la vuelta atrás: imagen anterior sobre un esquema más
//     nuevo): nil, con un aviso en el log con las dos versiones.
//
// goose crea la tabla de versiones si no existe al consultar el estado
// (.claude/rules/bd.md, Trampas): por eso antes se comprueba con
// to_regclass, que solo lee.
func CheckSchema(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS, logger *slog.Logger) error {
	var exists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", versionTable).Scan(&exists); err != nil {
		return fmt.Errorf("db: consultar el esquema: %w", err)
	}
	if !exists {
		return ErrNotMigrated
	}

	sqlDB := stdlib.OpenDBFromPool(pool) // cerrarlo no cierra el pool
	defer func() { _ = sqlDB.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations)
	if err != nil {
		return fmt.Errorf("db: %w", err)
	}

	// HasPending es la regla asimétrica: pendiente si falta una migración
	// del binario; las versiones de la BD que el binario no conoce no
	// cuentan. Una que falte por debajo de la máxima (desorden) es error.
	pending, err := p.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("db: comprobar migraciones pendientes: %w", err)
	}
	if pending {
		return ErrBehind
	}

	dbVersion, binaryVersion, err := p.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("db: leer versiones: %w", err)
	}
	if dbVersion > binaryVersion {
		logger.WarnContext(ctx, "database schema ahead of binary (rollback?)",
			"db_version", dbVersion, "binary_version", binaryVersion)
	}
	return nil
}
