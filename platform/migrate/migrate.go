// Package migrate aplica las migraciones de una app: es el subcomando
// migrate del contrato de la imagen. Las migraciones van dentro del binario
// (embed.FS) y solo se aplican aquí, nunca al arrancar (.claude/rules/bd.md).
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"github.com/polbarberoart/go-root/platform/applog"
	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/db"
)

// Up aplica las migraciones pendientes de migrations. Un cerrojo de sesión
// de Postgres (advisory lock) hace que un segundo migrate simultáneo espere
// al primero. Si una migración falla, el error la nombra.
//
// Si appRole no está vacío (DATABASE_APP_ROLE), después concede a ese rol
// leer y escribir filas en las tablas de la app y solo leer la tabla de
// versiones, sin DDL (grantAppRole). Al acabar, escribe la línea de fin de
// proceso (applog.ProcessFinished).
func Up(ctx context.Context, databaseURL config.Secret, migrations fs.FS, logger *slog.Logger, appRole string) (err error) {
	start := time.Now()
	defer func() { applog.ProcessFinished(ctx, logger, "migrate", start, err) }()

	// Validada en db.ParseConfig, que nunca deja salir el valor en un error.
	cfg, err := db.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	sqlDB := stdlib.OpenDB(*cfg.ConnConfig) // goose trabaja sobre database/sql
	defer func() { _ = sqlDB.Close() }()

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("migrate: cerrojo: %w", err)
	}
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations,
		goose.WithSessionLocker(locker), goose.WithSlog(logger))
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	results, err := p.Up(ctx)
	if err != nil {
		if pe, ok := errors.AsType[*goose.PartialError](err); ok && pe.Failed != nil && pe.Failed.Source != nil {
			return fmt.Errorf("migrate: falló %s: %w", pe.Failed.Source.Path, pe.Err)
		}
		return fmt.Errorf("migrate: %w", err)
	}
	for _, r := range results {
		logger.InfoContext(ctx, "migration applied", "migration", r.Source.Path, "duration_ms", r.Duration.Milliseconds())
	}
	if appRole == "" {
		return nil
	}
	if err := grantAppRole(ctx, sqlDB, appRole); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	logger.InfoContext(ctx, "app role granted")
	return nil
}

// grantAppRole deja al rol de la app (el de serve) leer y escribir filas en
// todas las tablas del esquema public, usar sus secuencias y solo leer la
// tabla de versiones de goose. No le concede DDL: que no pueda crear ni
// borrar tablas depende de que el rol no sea propietario ni tenga CREATE en
// el esquema, y eso lo comprueba cada guía de despliegue.
//
// Se repite en cada migrate: GRANT ... ON ALL TABLES solo cubre las tablas
// que existen, así que las nuevas quedan cubiertas sin ALTER DEFAULT
// PRIVILEGES. Todo en una transacción: o se aplica entero o nada. El error
// nombra la variable, nunca el rol (design de demo-walking-skeleton, D6).
func grantAppRole(ctx context.Context, sqlDB *sql.DB, appRole string) (err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("permisos de DATABASE_APP_ROLE: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err := checkAppRole(ctx, tx, appRole); err != nil {
		return err
	}

	// GRANT y REVOKE no admiten parámetros: el rol va citado como
	// identificador y la tabla de versiones es la de goose por defecto.
	role := pgx.Identifier{appRole}.Sanitize()
	versions := pgx.Identifier{goose.DefaultTablename}.Sanitize()
	for _, stmt := range []string{
		"GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO " + role,
		"GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO " + role,
		"REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON " + versions + " FROM " + role,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			// El texto del error de Postgres puede nombrar el rol: solo se
			// propaga su código (SQLSTATE), que nunca lo lleva.
			code := "desconocido"
			if pe, ok := errors.AsType[*pgconn.PgError](err); ok {
				code = pe.Code
			}
			return fmt.Errorf("permisos de DATABASE_APP_ROLE: falló %s (SQLSTATE %s)", strings.Fields(stmt)[0], code)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("permisos de DATABASE_APP_ROLE: confirmar: %w", err)
	}
	return nil
}

// checkAppRole rechaza un rol que no existe o que ya tiene DDL o más, también
// de forma indirecta: el usuario de migrate o un miembro suyo (el REVOKE le
// quitaría la escritura en la tabla de versiones), un superusuario, un rol
// interno de Postgres (pg_*), el propietario de alguna tabla de public o un
// miembro suyo, y un rol con CREATE en el esquema public o en la BD. Miembro
// con MEMBER y no USAGE: aunque no herede los permisos, puede hacer SET ROLE.
// "public" no está en pg_roles, así que también se rechaza: citado, un GRANT
// lo trataría como PUBLIC. Los errores nombran la variable, nunca el rol.
func checkAppRole(ctx context.Context, tx *sql.Tx, appRole string) error {
	var isCurrent, isSuper, memberOfCurrent, isInternal, ownsTables, createInPublic, createInDB bool
	err := tx.QueryRowContext(ctx, `
		SELECT r.rolname = current_user,
		       r.rolsuper,
		       pg_has_role(r.oid, current_user, 'MEMBER'),
		       r.rolname LIKE 'pg\_%',
		       EXISTS (SELECT 1 FROM pg_tables t WHERE t.schemaname = 'public' AND pg_has_role(r.oid, t.tableowner, 'MEMBER')),
		       has_schema_privilege(r.oid, 'public', 'CREATE'),
		       has_database_privilege(r.oid, current_database(), 'CREATE')
		FROM pg_roles r WHERE r.rolname = $1`, appRole).Scan(&isCurrent, &isSuper, &memberOfCurrent, &isInternal, &ownsTables, &createInPublic, &createInDB)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return errors.New("DATABASE_APP_ROLE: el rol no existe en la BD")
	case err != nil:
		return fmt.Errorf("permisos de DATABASE_APP_ROLE: comprobar el rol: %w", err)
	case isCurrent:
		return errors.New("DATABASE_APP_ROLE: no puede ser el usuario de migrate")
	// Superusuario antes que las comprobaciones indirectas: pg_has_role y
	// has_*_privilege son ciertos siempre para un superusuario.
	case isSuper:
		return errors.New("DATABASE_APP_ROLE: no puede ser superusuario")
	case memberOfCurrent:
		return errors.New("DATABASE_APP_ROLE: no puede ser miembro del usuario de migrate")
	case isInternal:
		return errors.New("DATABASE_APP_ROLE: no puede ser un rol interno de Postgres")
	case ownsTables:
		return errors.New("DATABASE_APP_ROLE: no puede ser propietario de tablas de la app ni miembro de su propietario")
	case createInPublic:
		return errors.New("DATABASE_APP_ROLE: no puede crear objetos en el esquema public (en PostgreSQL 14 o anterior, revoca CREATE en public a PUBLIC)")
	case createInDB:
		return errors.New("DATABASE_APP_ROLE: no puede crear esquemas en la BD")
	}
	return nil
}
