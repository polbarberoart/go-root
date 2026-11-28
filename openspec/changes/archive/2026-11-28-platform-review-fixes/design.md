# Design

## Context

Hallazgos 1, 2, 3 y 5 de la revisión del 28-11-2026 (proposal.md). Todo el código afectado viene de `fde-platform` y su revisión de seguridad de cierre no lo detectó. Solo el 1 está comprobado ejecutando código. Los otros se confirman aquí, con su test en rojo, antes de corregirlos: si un test no falla, el hallazgo no era real y se descarta sin tocar el código.

## Goals / Non-Goals

**Goals:**
- Cada arreglo, con un test que falla antes y pasa después.
- El cambio mínimo en cada fichero.

**Non-Goals:**
- Hallazgos 4 (apagado con SSE), 6 (cabeceras en un pánico) y 7 (`GOEXPERIMENT`): esperan a un fallo real.
- Hallazgo 8 (referencias a documentos de `fde-platform`): pieza 5.

## Decisions

### D1. `Secret` implementa `fmt.Formatter`

`Format(f fmt.State, verb rune)` escribe `fmt.Sprintf(fmt.FormatString(f, verb), "[REDACTED]")`. Con eso, ningún verbo llega al campo interno, y `%q` y `%x` siguen dando la codificación de `[REDACTED]`, como hoy. `String`, `GoString`, `LogValue` y `MarshalText` se quedan como están: los usan `slog`, JSON y las llamadas directas.

**El test cubre más verbos y también busca el secreto en hexadecimal.** El test actual solo busca el texto plano, y `%x` sobre los campos lo daría codificado sin que el test lo viera. Cubre `%v`, `%+v`, `%#v`, `%s`, `%q`, `%x`, `%X`, `%d`, `%t`, `%o`, `%b`, `%c`, `%U` y `%e`, el secreto solo y dentro de un struct.

**Alternativa descartada:** cambiar el campo a `[]byte` o a un puntero. No evita el problema con todos los verbos y cambia más código.

### D2. `checkAppRole` con pertenencia y privilegios de creación

La consulta añade, para el rol `r`:
- `pg_has_role(r.oid, current_user, 'MEMBER')`. Sustituye a `r.rolname = current_user`: es cierto también para el propio rol, así que lo cubre.
- `pg_has_role(r.oid, t.tableowner, 'MEMBER')` dentro del `EXISTS` sobre las tablas de `public`. Sustituye a `t.tableowner = r.rolname`.
- `has_schema_privilege(r.oid, 'public', 'CREATE')`.
- `has_database_privilege(r.oid, current_database(), 'CREATE')`.

**Por qué `MEMBER` y no `USAGE`:** quien es miembro puede hacer `SET ROLE` al otro rol y tener sus permisos, aunque no los herede automáticamente.

**Los errores** nombran la variable y el motivo, nunca el rol, como los actuales.

**Nota:** en PostgreSQL 14 o anterior, `PUBLIC` tiene `CREATE` en `public` por defecto, y todo rol fallaría. go-root usa la 18, y los servicios gestionados actuales (Azure Flexible Server, Cloud SQL, RDS) usan 15 o superior. Queda anotado en el mensaje de error: "revoca CREATE en public".

### D3. `pgtest` quita `dbname` y `database` de la query

Antes de devolver la URL, `q := u.Query(); q.Del("dbname"); q.Del("database"); u.RawQuery = q.Encode()`.

**El test** usa una `TEST_DATABASE_URL` con `?dbname=goroot` (con `t.Setenv`) y comprueba con `SELECT current_database()` que la conexión llega a la BD `test_…`.

### D4. Estado 0 en un corte sin respuesta

En la rama de `http.ErrAbortHandler`, el estado registrado es `rec.status` (0 si no se escribió nada) en vez de `statusOr200()`. Si el handler ya había escrito o hecho `Flush`, `rec.status` ya vale lo escrito. El nivel de log no cambia: un corte no es un error.

El test nuevo hace `panic(http.ErrAbortHandler)` sin escribir y espera estado 0 y `aborted: true`. El test existente, que escribe "parcial" antes, sigue esperando 200.

## Risks / Trade-offs

- **[Un rol hoy aceptado pasará a fallar en `migrate`]** → Es lo buscado. No hay ninguna instalación en uso.
- **[`fmt.FormatString` cambia la salida de algún verbo raro]** → Ninguna salida puede contener el valor. Solo cambia el texto de error de `fmt` (`%!d(string=[REDACTED])`).
- **[Estado 0 en dashboards]** → Es lo honesto: no hubo respuesta. Va siempre acompañado de `aborted: true`.
