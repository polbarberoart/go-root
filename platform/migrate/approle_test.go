//go:build integration

package migrate_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/polbarberoart/go-root/platform/config"
	"github.com/polbarberoart/go-root/platform/db"
	"github.com/polbarberoart/go-root/platform/migrate"
	"github.com/polbarberoart/go-root/platform/pgtest"
)

// Permisos del rol de la app tras migrate (spec image-contract;
// docs/base/bd.md, "Roles de BD").

func randomHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// newAppRole crea un rol de usar y tirar, solo con LOGIN, y programa su
// borrado. Se llama antes de pgtest.New: las limpiezas van en orden
// inverso, así que la BD (con los permisos del rol) se borra antes que el
// rol, y DROP ROLE no choca con objetos que dependen de él.
func newAppRole(t *testing.T) (name, password string) {
	t.Helper()
	name = "app_" + randomHex(t, 6)
	password = randomHex(t, 16)
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, pgtest.AdminURL())
	if err != nil {
		t.Fatalf("Postgres no responde; ejecuta `task db:up`: %v", err)
	}
	defer func() { _ = admin.Close(context.WithoutCancel(ctx)) }()
	// CREATE ROLE no admite parámetros: el nombre va citado y la contraseña
	// es hexadecimal, generada aquí.
	if _, err := admin.Exec(ctx, "CREATE ROLE "+pgx.Identifier{name}.Sanitize()+" LOGIN PASSWORD '"+password+"'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		admin, err := pgx.Connect(ctx, pgtest.AdminURL())
		if err != nil {
			t.Errorf("borrar el rol %s: %v", name, err)
			return
		}
		defer func() { _ = admin.Close(ctx) }()
		if _, err := admin.Exec(ctx, "DROP ROLE IF EXISTS "+pgx.Identifier{name}.Sanitize()); err != nil {
			t.Errorf("borrar el rol %s: %v", name, err)
		}
	})
	return name, password
}

// connectAs abre una conexión a la BD de dbURL con otro usuario.
func connectAs(t *testing.T, dbURL, user, password string) *pgx.Conn {
	t.Helper()
	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(user, password)
	conn, err := pgx.Connect(t.Context(), u.String())
	if err != nil {
		t.Fatalf("conectar como %s: %v", user, err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// itemsMigrations crea dos tablas: items con identity y tags con
// bigserial. Una columna identity no necesita permiso sobre su secuencia
// para el INSERT; una serial, sí (comprobado con la mutación del GRANT de
// secuencias, 27-11-2026). Las dos formas existen en Postgres.
// adminExec ejecuta stmt en la BD de dbURL con su propio usuario (el del
// compose, el mismo que usa migrate en estos tests).
func adminExec(t *testing.T, dbURL, stmt string) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()
	if _, err := conn.Exec(t.Context(), stmt); err != nil {
		t.Fatalf("%s: %v", stmt, err)
	}
}

func itemsMigrations() fstest.MapFS {
	return fstest.MapFS{
		"00001_items.sql": sqlFile("CREATE TABLE items (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name text NOT NULL);" +
			" CREATE TABLE tags (id bigserial PRIMARY KEY, label text NOT NULL);"),
	}
}

func upWithRole(t *testing.T, dbURL string, fsys fstest.MapFS, appRole string) error {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	return migrate.Up(t.Context(), config.NewSecret(dbURL), fsys, logger, appRole)
}

// wantDenied falla si err no es un error de permisos de Postgres.
func wantDenied(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: la BD lo permitió; se esperaba un error de permisos", what)
	}
	if !strings.Contains(err.Error(), "permission denied") && !strings.Contains(err.Error(), "must be owner") {
		t.Fatalf("%s: error = %v; se esperaba un error de permisos", what, err)
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Rol configurado
func TestAppRoleReadsAndWrites(t *testing.T) {
	role, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	if err := upWithRole(t, dbURL, itemsMigrations(), role); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	conn := connectAs(t, dbURL, role, pw)
	ctx := t.Context()
	var id int64
	if err := conn.QueryRow(ctx, "INSERT INTO items (name) VALUES ('a') RETURNING id").Scan(&id); err != nil {
		t.Fatalf("INSERT con secuencia: %v", err)
	}
	if _, err := conn.Exec(ctx, "UPDATE items SET name = 'b' WHERE id = $1", id); err != nil {
		t.Fatalf("UPDATE: %v", err)
	}
	var name string
	if err := conn.QueryRow(ctx, "SELECT name FROM items WHERE id = $1", id).Scan(&name); err != nil || name != "b" {
		t.Fatalf("SELECT: name = %q, err = %v", name, err)
	}
	if _, err := conn.Exec(ctx, "DELETE FROM items WHERE id = $1", id); err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	if _, err := conn.Exec(ctx, "INSERT INTO tags (label) VALUES ('x')"); err != nil {
		t.Fatalf("INSERT con bigserial (necesita USAGE sobre la secuencia): %v", err)
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Tabla de versiones
func TestAppRoleVersionTableReadOnly(t *testing.T) {
	role, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	if err := upWithRole(t, dbURL, itemsMigrations(), role); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// Escritura concedida por otra vía (a mano, o un migrate anterior con
	// otra versión): el REVOKE del siguiente migrate tiene que quitarla.
	adminExec(t, dbURL, "GRANT INSERT, UPDATE, DELETE, TRUNCATE ON goose_db_version TO "+pgx.Identifier{role}.Sanitize())
	if err := upWithRole(t, dbURL, itemsMigrations(), role); err != nil {
		t.Fatalf("segundo migrate, sin pendientes: %v", err)
	}
	conn := connectAs(t, dbURL, role, pw)
	ctx := t.Context()
	var n int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM goose_db_version").Scan(&n); err != nil {
		t.Fatalf("leer la tabla de versiones: %v", err)
	}
	for _, stmt := range []string{
		"INSERT INTO goose_db_version (version_id, is_applied) VALUES (999, true)",
		"UPDATE goose_db_version SET is_applied = false",
		"DELETE FROM goose_db_version",
		"TRUNCATE goose_db_version",
		// La secuencia de su id tampoco: el GRANT de secuencias de public le
		// daba USAGE (auditoría externa del 28-11-2026, hallazgo 13).
		"SELECT nextval(pg_get_serial_sequence('public.goose_db_version', 'id'))",
	} {
		_, err := conn.Exec(ctx, stmt)
		wantDenied(t, stmt, err)
	}

	// Lo que hace serve al arrancar, con su rol: leer la tabla de versiones
	// le basta para comprobar el esquema (hallazgo 9 de la misma auditoría).
	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(role, pw)
	pool, err := db.Open(ctx, config.NewSecret(u.String()))
	if err != nil {
		t.Fatalf("abrir el pool con el rol de la app: %v", err)
	}
	defer pool.Close()
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	if err := db.CheckSchema(ctx, pool, itemsMigrations(), logger); err != nil {
		t.Errorf("CheckSchema con el rol de la app: %v", err)
	}
}

// Varios migrate a la vez sobre una BD al día: goose suelta su cerrojo
// antes de los GRANT, y dos GRANT simultáneos sobre las mismas tablas
// pueden chocar con "tuple concurrently updated" (auditoría externa del
// 28-11-2026, hallazgo 3).
// Escenario: image-contract › Permisos del rol de la app tras migrate › Concesión concurrente
func TestAppRoleConcurrentGrants(t *testing.T) {
	role, _ := newAppRole(t)
	dbURL := pgtest.New(t)
	if err := upWithRole(t, dbURL, itemsMigrations(), role); err != nil {
		t.Fatalf("migrate inicial: %v", err)
	}
	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = upWithRole(t, dbURL, itemsMigrations(), role) })
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("migrate concurrente %d: %v", i, err)
		}
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Sin DDL
func TestAppRoleWithoutDDL(t *testing.T) {
	role, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	if err := upWithRole(t, dbURL, itemsMigrations(), role); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	conn := connectAs(t, dbURL, role, pw)
	for _, stmt := range []string{
		"CREATE TABLE intruder (id int)",
		"DROP TABLE items",
		"ALTER TABLE items ADD COLUMN x int",
	} {
		_, err := conn.Exec(t.Context(), stmt)
		wantDenied(t, stmt, err)
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Tabla nueva en otra versión
func TestAppRoleNewTable(t *testing.T) {
	role, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	fsys := itemsMigrations()
	if err := upWithRole(t, dbURL, fsys, role); err != nil {
		t.Fatalf("primer migrate: %v", err)
	}
	fsys["00002_notes.sql"] = sqlFile("CREATE TABLE notes (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, body text);")
	if err := upWithRole(t, dbURL, fsys, role); err != nil {
		t.Fatalf("segundo migrate: %v", err)
	}
	conn := connectAs(t, dbURL, role, pw)
	if _, err := conn.Exec(t.Context(), "INSERT INTO notes (body) VALUES ('x')"); err != nil {
		t.Fatalf("INSERT en la tabla nueva: %v", err)
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Rol inexistente
func TestAppRoleMissing(t *testing.T) {
	dbURL := pgtest.New(t)
	missing := "no_existe_" + randomHex(t, 6)
	err := upWithRole(t, dbURL, itemsMigrations(), missing)
	if err == nil {
		t.Fatal("migrate con un rol inexistente terminó sin error")
	}
	if !strings.Contains(err.Error(), "DATABASE_APP_ROLE") || !strings.Contains(err.Error(), "no existe") {
		t.Errorf("el error no dice que el rol de DATABASE_APP_ROLE no existe: %v", err)
	}
	if strings.Contains(err.Error(), missing) {
		t.Errorf("el error lleva el valor de la variable: %v", err)
	}
}

// public no es un rol de pg_roles: citado como "public", un GRANT lo
// trataría como PUBLIC y concedería a todos los roles. Tiene que fallar sin
// conceder nada.
// Escenario: image-contract › Permisos del rol de la app tras migrate › Rol inexistente
func TestAppRolePublicRejected(t *testing.T) {
	probe, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	err := upWithRole(t, dbURL, itemsMigrations(), "public")
	if err == nil || !strings.Contains(err.Error(), "DATABASE_APP_ROLE") {
		t.Fatalf("migrate con DATABASE_APP_ROLE=public: err = %v; se esperaba un error que nombre la variable", err)
	}
	conn := connectAs(t, dbURL, probe, pw)
	_, err = conn.Exec(t.Context(), "SELECT * FROM items")
	wantDenied(t, "SELECT de un rol cualquiera tras DATABASE_APP_ROLE=public", err)
}

// El rol de la app no puede ser uno que ya tiene DDL o más: el usuario de
// migrate (el REVOKE le quitaría la escritura en la tabla de versiones), un
// superusuario, un rol interno de Postgres ni el propietario de una tabla.
// Hallazgo de /code-review de la fase 2 (demo-walking-skeleton).
// Escenario: image-contract › Permisos del rol de la app tras migrate › Sin DDL
func TestAppRoleWithPrivilegesRejected(t *testing.T) {
	superRole, _ := newAppRole(t)
	ownerRole, _ := newAppRole(t)
	dbURL := pgtest.New(t)
	adminExec(t, dbURL, "ALTER ROLE "+pgx.Identifier{superRole}.Sanitize()+" SUPERUSER")

	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	migrateUser := u.User.Username()

	if err := upWithRole(t, dbURL, itemsMigrations(), ""); err != nil {
		t.Fatalf("migrate inicial: %v", err)
	}
	adminExec(t, dbURL, "ALTER TABLE tags OWNER TO "+pgx.Identifier{ownerRole}.Sanitize())

	for _, tc := range []struct{ name, role, want string }{
		{"usuario de migrate", migrateUser, "usuario de migrate"},
		{"superusuario", superRole, "superusuario"},
		{"rol interno", "pg_write_all_data", "rol interno"},
		{"propietario de una tabla", ownerRole, "propietario"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := upWithRole(t, dbURL, itemsMigrations(), tc.role)
			if err == nil {
				t.Fatal("migrate lo aceptó; se esperaba un error")
			}
			if !strings.Contains(err.Error(), "DATABASE_APP_ROLE") || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v; se esperaba que nombrara DATABASE_APP_ROLE y %q", err, tc.want)
			}
			if strings.Contains(err.Error(), tc.role) {
				t.Errorf("el error lleva el valor de la variable: %v", err)
			}
		})
	}
	// El usuario de migrate sigue pudiendo registrar migraciones nuevas.
	fsys := itemsMigrations()
	fsys["00002_notes.sql"] = sqlFile("CREATE TABLE notes (id int PRIMARY KEY);")
	if err := upWithRole(t, dbURL, fsys, ""); err != nil {
		t.Fatalf("migrate posterior: %v", err)
	}
}

// El DDL también llega de forma indirecta: siendo miembro de un rol que lo
// tiene (puede hacer SET ROLE) o con CREATE en el esquema public o en la BD.
// Hallazgo 2 de /code-review del 28-11-2026 (platform-review-fixes).
// Escenario: image-contract › Permisos del rol de la app tras migrate › Rol con DDL indirecto
func TestAppRoleWithIndirectDDLRejected(t *testing.T) {
	ownerRole, _ := newAppRole(t)
	memberOfMigrate, _ := newAppRole(t)
	memberOfOwner, _ := newAppRole(t)
	createInPublic, _ := newAppRole(t)
	createInDB, _ := newAppRole(t)
	// Auditoría externa del 28-11-2026, hallazgo 2: atributos y permisos que
	// no se heredan pero se alcanzan con SET ROLE.
	superGroup, _ := newAppRole(t)
	memberOfSuper, _ := newAppRole(t)
	createGroup, _ := newAppRole(t)
	noInheritMember, _ := newAppRole(t)
	memberOfWriteAll, _ := newAppRole(t)
	createDB, _ := newAppRole(t)
	createRole, _ := newAppRole(t)
	createRoleGroup, _ := newAppRole(t)
	memberOfCreateRole, _ := newAppRole(t)
	dbURL := pgtest.New(t)

	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	migrateUser := u.User.Username()
	dbName := strings.TrimPrefix(u.Path, "/")

	if err := upWithRole(t, dbURL, itemsMigrations(), ""); err != nil {
		t.Fatalf("migrate inicial: %v", err)
	}
	id := func(s string) string { return pgx.Identifier{s}.Sanitize() }
	adminExec(t, dbURL, "ALTER TABLE tags OWNER TO "+id(ownerRole))
	adminExec(t, dbURL, "GRANT "+id(migrateUser)+" TO "+id(memberOfMigrate))
	adminExec(t, dbURL, "GRANT "+id(ownerRole)+" TO "+id(memberOfOwner))
	adminExec(t, dbURL, "GRANT CREATE ON SCHEMA public TO "+id(createInPublic))
	adminExec(t, dbURL, "GRANT CREATE ON DATABASE "+id(dbName)+" TO "+id(createInDB))
	adminExec(t, dbURL, "ALTER ROLE "+id(superGroup)+" SUPERUSER")
	adminExec(t, dbURL, "GRANT "+id(superGroup)+" TO "+id(memberOfSuper))
	adminExec(t, dbURL, "GRANT CREATE ON SCHEMA public TO "+id(createGroup))
	adminExec(t, dbURL, "GRANT "+id(createGroup)+" TO "+id(noInheritMember)+" WITH INHERIT FALSE")
	adminExec(t, dbURL, "GRANT pg_write_all_data TO "+id(memberOfWriteAll))
	adminExec(t, dbURL, "ALTER ROLE "+id(createDB)+" CREATEDB")
	adminExec(t, dbURL, "ALTER ROLE "+id(createRole)+" CREATEROLE")
	adminExec(t, dbURL, "ALTER ROLE "+id(createRoleGroup)+" CREATEROLE")
	adminExec(t, dbURL, "GRANT "+id(createRoleGroup)+" TO "+id(memberOfCreateRole))

	for _, tc := range []struct{ name, role, want string }{
		{"miembro del usuario de migrate", memberOfMigrate, "miembro del usuario de migrate"},
		{"miembro del propietario de una tabla", memberOfOwner, "propietario"},
		{"CREATE en el esquema public", createInPublic, "esquema public"},
		{"CREATE en la BD", createInDB, "crear esquemas"},
		{"miembro de un superusuario", memberOfSuper, "superusuario"},
		{"miembro sin herencia de un rol con CREATE en public", noInheritMember, "esquema public"},
		{"miembro de un rol interno", memberOfWriteAll, "rol interno"},
		{"CREATEDB", createDB, "CREATEDB"},
		{"CREATEROLE", createRole, "CREATEROLE"},
		{"miembro de un rol con CREATEROLE", memberOfCreateRole, "CREATEROLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := upWithRole(t, dbURL, itemsMigrations(), tc.role)
			if err == nil {
				t.Fatal("migrate lo aceptó; se esperaba un error")
			}
			if !strings.Contains(err.Error(), "DATABASE_APP_ROLE") || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v; se esperaba que nombrara DATABASE_APP_ROLE y %q", err, tc.want)
			}
			if strings.Contains(err.Error(), tc.role) {
				t.Errorf("el error lleva el valor de la variable: %v", err)
			}
			// Sin conceder nada: ningún GRANT sobre las tablas para ese rol.
			conn, err := pgx.Connect(t.Context(), dbURL)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close(context.WithoutCancel(t.Context())) }()
			var grants int
			if err := conn.QueryRow(t.Context(),
				"SELECT count(*) FROM information_schema.role_table_grants WHERE grantee = $1", tc.role).Scan(&grants); err != nil {
				t.Fatal(err)
			}
			if grants != 0 {
				t.Errorf("el rol recibió %d permisos sobre tablas; se esperaba ninguno", grants)
			}
		})
	}
}

// Escenario: image-contract › Permisos del rol de la app tras migrate › Sin rol configurado
func TestNoAppRoleGrantsNothing(t *testing.T) {
	role, pw := newAppRole(t)
	dbURL := pgtest.New(t)
	if err := upWithRole(t, dbURL, itemsMigrations(), ""); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := upWithRole(t, dbURL, itemsMigrations(), ""); err != nil {
		t.Fatalf("segundo migrate, sin pendientes: %v", err)
	}
	conn := connectAs(t, dbURL, role, pw)
	for _, stmt := range []string{
		"SELECT * FROM items",
		"INSERT INTO tags (label) VALUES ('x')",
		"SELECT nextval('tags_id_seq')",
		"SELECT * FROM goose_db_version",
	} {
		_, err := conn.Exec(t.Context(), stmt)
		wantDenied(t, stmt+" sin rol configurado", err)
	}
}
