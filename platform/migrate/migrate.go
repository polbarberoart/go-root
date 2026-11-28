// Package migrate aplica las migraciones de una app: es el subcomando
// migrate del contrato de la imagen. Las migraciones van dentro del binario
// (embed.FS) y solo se aplican aquí, nunca al arrancar (docs/base/bd.md).
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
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
//
// Una señal de apagado (SIGTERM o SIGINT) cancela lo que esté haciendo,
// también la espera del cerrojo, y Up termina con error y su línea de fin
// de proceso, como server.Run en serve (auditoría externa del 28-11-2026,
// hallazgo 5). La migración en curso se deshace con su transacción; una
// marcada -- +goose NO TRANSACTION queda a medias (docs/base/bd.md,
// "Trampas"). Una segunda señal termina el proceso en el acto.
func Up(ctx context.Context, databaseURL config.Secret, migrations fs.FS, logger *slog.Logger, appRole string) (err error) {
	start := time.Now()
	logCtx := ctx
	defer func() { applog.ProcessFinished(logCtx, logger, "migrate", start, err) }()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, os.Interrupt)
	defer stop()
	// Tras la primera señal se deja de capturar, como en server.Run: una
	// segunda termina el proceso aunque la migración no responda.
	go func() {
		<-ctx.Done()
		stop()
	}()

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
// borrar tablas depende de que el rol no lo tenga por otro camino, y eso lo
// comprueba checkAppRole hasta donde puede (docs/base/bd.md, "Roles de BD").
//
// Se repite en cada migrate: GRANT ... ON ALL TABLES solo cubre las tablas
// que existen, así que las nuevas quedan cubiertas sin ALTER DEFAULT
// PRIVILEGES. Todo en una transacción: o se aplica entero o nada. El error
// nombra la variable, nunca el rol (docs/base/bd.md, "Roles de BD").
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

	// goose suelta su cerrojo de sesión al terminar Up, y no lo toma si no
	// hay migraciones pendientes: dos migrate a la vez llegarían aquí juntos
	// y sus GRANT chocarían ("tuple concurrently updated", SQLSTATE XX000).
	// El mismo id que goose: tampoco coinciden con otro migrate que esté
	// migrando. Se suelta solo al terminar la transacción (auditoría externa
	// del 28-11-2026, hallazgo 3).
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", lock.DefaultLockID); err != nil {
		return fmt.Errorf("permisos de DATABASE_APP_ROLE: cerrojo: %w", err)
	}

	if err := checkAppRole(ctx, tx, appRole); err != nil {
		return err
	}

	// GRANT y REVOKE no admiten parámetros: el rol va citado como
	// identificador y la tabla de versiones es la de goose por defecto, en
	// public como los GRANT (sin cualificar, dependería del search_path).
	// Su id es una columna identity: el GRANT de secuencias le daría USAGE
	// sobre su secuencia, y con nextval podría alterarla (auditoría externa
	// del 28-11-2026, hallazgo 13). pg_get_serial_sequence devuelve el
	// nombre ya citado y cualificado.
	role := pgx.Identifier{appRole}.Sanitize()
	versions := pgx.Identifier{"public", goose.DefaultTablename}.Sanitize()
	var versionsSeq string
	if err := tx.QueryRowContext(ctx, "SELECT pg_get_serial_sequence($1, 'id')", versions).Scan(&versionsSeq); err != nil {
		return fmt.Errorf("permisos de DATABASE_APP_ROLE: secuencia de la tabla de versiones: %w", err)
	}
	for _, stmt := range []string{
		"GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO " + role,
		"GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO " + role,
		"REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON " + versions + " FROM " + role,
		"REVOKE USAGE, UPDATE ON SEQUENCE " + versionsSeq + " FROM " + role,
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
// de forma indirecta. El rol de la app no puede ser:
//
//   - el usuario de migrate ni un miembro suyo (el REVOKE le quitaría la
//     escritura en la tabla de versiones);
//   - el propietario de alguna tabla de public ni un miembro suyo;
//   - ni él ni ningún rol del que sea miembro: superusuario, con CREATEDB o
//     CREATEROLE, un rol interno de Postgres (pg_*, como pg_write_all_data o
//     pg_database_owner) o con CREATE en el esquema public o en la BD.
//
// Miembro con MEMBER, directo o indirecto: aunque no herede los permisos ni
// los atributos (SUPERUSER, CREATEDB y CREATEROLE nunca se heredan), puede
// hacer SET ROLE. Por eso los atributos y has_*_privilege se miran en cada
// rol del que es miembro, no solo en él (auditoría externa del 28-11-2026,
// hallazgo 2; "Role Membership" de la documentación de PostgreSQL 18,
// consultada el 28-11-2026). Se rechaza también lo que solo da MEMBER sin
// SET ni herencia: es más simple y el rol de serve no lo necesita.
//
// "public" no está en pg_roles, así que también se rechaza: citado, un GRANT
// lo trataría como PUBLIC. Los errores nombran la variable, nunca el rol.
func checkAppRole(ctx context.Context, tx *sql.Tx, appRole string) error {
	var isCurrent, isSuper, memberOfCurrent, ownsTables bool
	var memberOfSuper, internal, createDB, createRole, createInPublic, createInDB bool
	// pg_has_role(r, r, 'MEMBER') es cierto: m incluye al propio r.
	err := tx.QueryRowContext(ctx, `
		SELECT r.rolname = current_user,
		       r.rolsuper,
		       pg_has_role(r.oid, current_user, 'MEMBER'),
		       EXISTS (SELECT 1 FROM pg_tables t WHERE t.schemaname = 'public' AND pg_has_role(r.oid, t.tableowner, 'MEMBER')),
		       bool_or(m.rolsuper),
		       bool_or(m.rolname LIKE 'pg\_%'),
		       bool_or(m.rolcreatedb),
		       bool_or(m.rolcreaterole),
		       bool_or(has_schema_privilege(m.oid, 'public', 'CREATE')),
		       bool_or(has_database_privilege(m.oid, current_database(), 'CREATE'))
		FROM pg_roles r
		JOIN pg_roles m ON pg_has_role(r.oid, m.oid, 'MEMBER')
		WHERE r.rolname = $1
		GROUP BY r.oid, r.rolname, r.rolsuper`, appRole).Scan(&isCurrent, &isSuper, &memberOfCurrent, &ownsTables,
		&memberOfSuper, &internal, &createDB, &createRole, &createInPublic, &createInDB)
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
	case ownsTables:
		return errors.New("DATABASE_APP_ROLE: no puede ser propietario de tablas de la app ni miembro de su propietario")
	case memberOfSuper:
		return errors.New("DATABASE_APP_ROLE: no puede ser miembro de un superusuario")
	case internal:
		return errors.New("DATABASE_APP_ROLE: no puede ser un rol interno de Postgres ni miembro de uno")
	case createDB, createRole:
		return errors.New("DATABASE_APP_ROLE: no puede tener CREATEDB ni CREATEROLE, ni ser miembro de un rol que los tenga (en Google Cloud SQL y Azure, crea el rol con CREATE ROLE y sin cloudsqlsuperuser ni azure_pg_admin)")
	case createInPublic:
		return errors.New("DATABASE_APP_ROLE: no puede crear objetos en el esquema public (en PostgreSQL 14 o anterior, revoca CREATE en public a PUBLIC)")
	case createInDB:
		return errors.New("DATABASE_APP_ROLE: no puede crear esquemas en la BD")
	}
	return nil
}
