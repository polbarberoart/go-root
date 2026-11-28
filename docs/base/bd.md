# Base de datos

Léelo cuando toques migraciones, queries, `platform/db`, `platform/migrate` o el esquema de una app. PostgreSQL sin ORM: sqlc, pgx y goose.

## Datos y flujos

Son valores por defecto: una app puede apartarse de ellos justificándolo en su design.

- **Importes**: `numeric` en Postgres, nunca `float`. La librería de Go está pendiente de decidir (`docs/proyecto/decisiones.md`, decisiones abiertas). Los redondeos van en una función pura con tests.
- **Concurrencia**:
  - Los documentos editables llevan una columna `version` y el `UPDATE` es condicional. Si no afecta a ninguna fila, el usuario ve "lo ha cambiado otra persona".
  - **Cantidades y stock se actualizan de forma atómica en la BD**, nunca leyendo, calculando en Go y escribiendo.
- **Auditoría**: toda acción que cambia el estado de un documento escribe quién, qué, cuándo, antes y después, **en la misma transacción**. El log no es auditoría.

## Esquema

- **Se decide en el design, no en el `apply`.**
  - Tablas, restricciones e índices van en el `design.md`, con los volúmenes esperados y las consultas principales que justifican cada índice. La migración solo traslada lo aprobado.
  - Un esquema que parece correcto con datos de prueba puede bloquear, o quedarse sin un índice que necesita, con datos reales.
  - Toda migración la revisa Pol a mano.
- **Sin lógica oculta en la BD**: nada de triggers, procedimientos almacenados, funciones con reglas de negocio ni RLS. La auditoría se escribe en Go en la misma transacción, y el aislamiento entre proyectos es una BD por proyecto.
- **Excepción: vistas de solo lectura en el esquema `reporting`**, como contrato de datos estable para una capa analítica (el BI del cliente).
  - Proyectan y agregan para leer; nunca contienen reglas que la app necesite para funcionar.
  - Se crean con migraciones, como el resto del esquema.

## Migraciones

- **goose, en SQL, embebidas en el binario** (`embed.FS`). Solo las aplica el subcomando `migrate`, con un cerrojo de Postgres para que dos ejecuciones no se pisen.
- **El arranque nunca migra ni escribe.** `serve` solo lee el estado del esquema (spec `image-contract`):
  - no arranca si a la BD le falta una migración del binario;
  - sí arranca si la BD va igual **o por delante**, porque eso es la vuelta atrás: la imagen anterior sobre un esquema más nuevo.

  Comparar las versiones con `!=` rompe la vuelta atrás.
- **Expand/contract**: un cambio incompatible se hace en dos despliegues.
  - Primero se añade lo nuevo sin quitar lo viejo.
  - Lo viejo se quita cuando ningún código desplegado lo usa.
  - Nunca se renombra ni se borra en el mismo despliegue que el código que deja de usarlo.
- **Nunca se edita una migración aplicada**: se escribe otra.

## Roles de BD

- **`serve` usa un rol sin DDL**: solo `SELECT`, `INSERT`, `UPDATE` y `DELETE` sobre las tablas de la app. **`migrate` usa el rol propietario.**
  - Es la misma variable `DATABASE_URL`, con otro valor en el job de migración.
  - Así, aunque el código intentara crear algo al arrancar, la BD lo rechaza.
  - Lo configura el despliegue de cada proyecto.
- **Los permisos los concede `migrate`**, con `DATABASE_APP_ROLE` (el nombre del rol de `serve`) en el job de migración. Tras migrar, en una transacción:
  - concede DML sobre **todas** las tablas de `public`, y `USAGE, SELECT` sobre sus secuencias;
  - quita la escritura en `goose_db_version`, que `serve` solo lee.
- **`migrate` rechaza como rol de la app** (`checkAppRole`; D2 de `platform-review-fixes`):
  - un rol que no existe;
  - el propio usuario de `migrate`, porque el `REVOKE` le quitaría la escritura en la tabla de versiones, o un miembro suyo;
  - un superusuario o un rol interno `pg_*`;
  - el propietario de tablas de `public` o un miembro suyo;
  - un rol con `CREATE` en `public` o en la BD.
- **Se repite en cada ejecución**, así que una tabla nueva queda cubierta sin `ALTER DEFAULT PRIVILEGES`.
- **El error nombra la variable, nunca el rol.**
- **Descartado**: los `GRANT` en las migraciones (habría que acordarse en cada una) y gestionar los permisos desde la infraestructura como código (los ataría a una herramienta de despliegue).
- **Lo que `migrate` no puede garantizar del todo**: que el rol de `serve` no reciba DDL por otro camino, como un rol de administración del proveedor (`cloudsqlsuperuser` en Google Cloud, `azure_pg_admin` en Azure) u otro esquema con `CREATE`. Por eso, el despliegue de cada proyecto lo comprueba contra la BD real con un `CREATE TABLE` que tiene que fallar.

## Tests

Van contra el Postgres real del compose (`task db:up`), con una BD propia por test, creada desde una plantilla y borrada al acabar (`platform/pgtest`). Nunca contra dobles en memoria: no reproducen bloqueos, restricciones ni el `UPDATE` condicional.

## Trampas

- **goose: `HasPending` y `GetVersions` crean la tabla de versiones si no existe** (`initialize` → `ensureVersionTable`, `provider_run.go` de v3.29.0, leído el 23-11-2026). Llamarlos en el arranque haría que `serve` escribiera en una BD sin migrar. Por eso, antes se comprueba con una consulta de solo lectura (`to_regclass`) que la tabla existe.
- **Una columna `GENERATED … AS IDENTITY` no necesita permiso sobre su secuencia para el `INSERT`; una `serial` sí.** Un test que solo use columnas identity no detecta que falta el `GRANT` de secuencias. (27-11-2026)
- **Postgres 18 o posterior en Docker**: el volumen se monta en `/var/lib/postgresql`, no en `/var/lib/postgresql/data` (`PGDATA` pasa a `/var/lib/postgresql/18/docker`; hub.docker.com/_/postgres, 21-11-2026).
